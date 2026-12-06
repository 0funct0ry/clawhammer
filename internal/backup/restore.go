package backup

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// RestoreOptions configures Restore.
type RestoreOptions struct {
	Archive string
	Store   *store.Store // migrated, normally empty
	Blobs   blob.Store
	DataDir string
	// ConfigPath is where the archived config file is written; "" means $XDG_CONFIG_HOME/clawhammer/clawhammer.toml.
	ConfigPath string
	// Force wipes existing rows first and replaces an existing master key.
	Force   bool
	Version string
	Warn    io.Writer
}

// Result summarises a restore.
type Result struct {
	Manifest   *Manifest
	ConfigPath string // where the config file was written ("" when the archive had none)
	Rows       int64
}

// ReadManifest returns the manifest of an archive without extracting it.
func ReadManifest(path string) (*Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := zstd.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("archive has no manifest.json")
		}
		if err != nil {
			return nil, err
		}
		if h.Name == "manifest.json" {
			var m Manifest
			return &m, json.NewDecoder(tr).Decode(&m)
		}
	}
}

// safeJoin joins an archive path under root and rejects traversal.
func safeJoin(root, name string) (string, error) {
	p := filepath.Join(root, filepath.FromSlash(name))
	if p != root && !strings.HasPrefix(p, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("unsafe path in archive: %q", name)
	}
	return p, nil
}

// Restore rebuilds a data directory and database from an archive: it unpacks into a staging directory while
// verifying every checksum, loads the database in one transaction, then moves Repositories and blobs into place.
func Restore(ctx context.Context, o RestoreOptions) (*Result, error) {
	staging, err := os.MkdirTemp(filepath.Join(o.DataDir, "tmp"), "restore-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)

	man, err := extract(o.Archive, staging)
	if err != nil {
		return nil, err
	}
	if man.Format != FormatVersion {
		return nil, fmt.Errorf("unsupported archive format %d", man.Format)
	}
	if pending, err := o.Store.Pending(ctx); err != nil || pending > 0 {
		return nil, fmt.Errorf("the target database must be migrated before restore")
	}
	var have int
	_ = o.Store.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&have)
	if man.SchemaVersion > have {
		return nil, fmt.Errorf("the archive has schema version %d but this binary only knows %d: restore with a newer clawhammer", man.SchemaVersion, have)
	}

	if err := checkEmpty(ctx, o); err != nil {
		return nil, err
	}
	res := &Result{Manifest: man}
	if err := loadDatabase(ctx, o, staging, man, res); err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	if err := placeRepos(o, staging); err != nil {
		return nil, err
	}
	if err := placeBlobs(ctx, o, staging); err != nil {
		return nil, err
	}
	if p := filepath.Join(staging, "master.key"); man.MasterKey {
		if err := os.Rename(p, filepath.Join(o.DataDir, "master.key")); err != nil {
			return nil, err
		}
	} else if o.Warn != nil {
		fmt.Fprintln(o.Warn, "warning: the archive has no master.key; stored Secrets stay unreadable until you place the original master.key in the data directory")
	}
	if man.Config {
		res.ConfigPath, err = placeConfig(o, filepath.Join(staging, "config", "clawhammer.toml"))
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

func extract(archive, staging string) (*Manifest, error) {
	f, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := zstd.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	sums := map[string]string{}
	var man *Manifest
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read archive: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if h.Name == "manifest.json" {
			man = &Manifest{}
			if err := json.NewDecoder(tr).Decode(man); err != nil {
				return nil, fmt.Errorf("manifest: %w", err)
			}
			continue
		}
		dst, err := safeJoin(staging, h.Name)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return nil, err
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return nil, err
		}
		hash := sha256.New()
		_, err = io.Copy(io.MultiWriter(out, hash), tr)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return nil, err
		}
		sums[h.Name] = hex.EncodeToString(hash.Sum(nil))
	}
	if man == nil {
		return nil, fmt.Errorf("archive has no manifest.json (incomplete dump?)")
	}
	for name, want := range man.Files {
		if sums[name] != want {
			return nil, fmt.Errorf("checksum mismatch or missing file: %s", name)
		}
	}
	for name := range sums {
		if _, ok := man.Files[name]; !ok {
			return nil, fmt.Errorf("file not listed in the manifest: %s", name)
		}
	}
	return man, nil
}

// checkEmpty refuses to restore over data unless Force is set, in which case existing rows are removed.
func checkEmpty(ctx context.Context, o RestoreOptions) error {
	var users, repos int
	_ = o.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&users)
	_ = o.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM repos`).Scan(&repos)
	if users == 0 && repos == 0 {
		if entries, _ := os.ReadDir(filepath.Join(o.DataDir, "repos")); len(entries) > 0 && !o.Force {
			return fmt.Errorf("the data directory already holds Repositories; restore needs an empty one (use --force to overwrite)")
		}
		return nil
	}
	if !o.Force {
		return fmt.Errorf("the target already holds %d users and %d Repositories; restore needs an empty instance (use --force to overwrite)", users, repos)
	}
	order, _, err := tables(ctx, o.Store.DB, o.Store.Dialect)
	if err != nil {
		return err
	}
	tx, err := o.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if o.Store.Dialect == store.SQLite {
		_, _ = tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`)
	}
	for i := len(order) - 1; i >= 0; i-- {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+quoteIdent(order[i])); err != nil {
			return fmt.Errorf("clear %s: %w", order[i], err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(o.DataDir, "repos"))
	return os.MkdirAll(filepath.Join(o.DataDir, "repos"), 0o700)
}

func loadDatabase(ctx context.Context, o RestoreOptions, staging string, man *Manifest, res *Result) error {
	order, cyclic, err := tables(ctx, o.Store.DB, o.Store.Dialect)
	if err != nil {
		return err
	}
	tx, err := o.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if o.Store.Dialect == store.SQLite {
		if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
			return err
		}
	}
	for _, t := range order {
		if _, ok := man.Tables[t]; !ok {
			continue
		}
		f, err := os.Open(filepath.Join(staging, "db", t+".jsonl"))
		if err != nil {
			return err
		}
		_, n, err := importTable(ctx, tx, o.Store, f, cyclic[t])
		_ = f.Close()
		if err != nil {
			return err
		}
		if n != man.Tables[t] {
			return fmt.Errorf("%s: restored %d rows, manifest says %d", t, n, man.Tables[t])
		}
		res.Rows += n
	}
	for t := range man.Tables {
		if _, err := os.Stat(filepath.Join(staging, "db", t+".jsonl")); err != nil {
			return fmt.Errorf("table %s missing from archive", t)
		}
	}
	return tx.Commit()
}

func placeRepos(o RestoreOptions, staging string) error {
	src := filepath.Join(staging, "repos")
	owners, err := os.ReadDir(src)
	if err != nil {
		return nil // no Repositories
	}
	for _, ow := range owners {
		dstOwner := filepath.Join(o.DataDir, "repos", ow.Name())
		if err := os.MkdirAll(dstOwner, 0o700); err != nil {
			return err
		}
		repos, _ := os.ReadDir(filepath.Join(src, ow.Name()))
		for _, r := range repos {
			dst := filepath.Join(dstOwner, r.Name())
			if err := os.RemoveAll(dst); err != nil {
				return err
			}
			for _, sub := range []string{"objects", "refs"} { // keep empty dirs a bare repository needs
				_ = os.MkdirAll(filepath.Join(filepath.Join(src, ow.Name(), r.Name()), sub), 0o700)
			}
			if err := os.Rename(filepath.Join(src, ow.Name(), r.Name()), dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func placeBlobs(ctx context.Context, o RestoreOptions, staging string) error {
	root := filepath.Join(staging, "blobs")
	if _, err := os.Stat(root); err != nil || o.Blobs == nil {
		return nil
	}
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		fi, err := d.Info()
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = o.Blobs.PutStream(ctx, filepath.ToSlash(rel), f, fi.Size())
		return err
	})
}

// placeConfig writes the archived config to path (or the XDG default) without ever overwriting a file:
// an existing one keeps its place and the archived copy is saved next to it as clawhammer.toml.restored.
func placeConfig(o RestoreOptions, from string) (string, error) {
	dst := o.ConfigPath
	if dst == "" {
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".config")
		}
		dst = filepath.Join(base, "clawhammer", "clawhammer.toml")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return "", err
	}
	if _, err := os.Stat(dst); err == nil {
		dst += ".restored"
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return "", err
	}
	return dst, os.WriteFile(dst, b, 0o600)
}
