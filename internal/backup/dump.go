package backup

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// FormatVersion is the archive layout version recorded in the manifest.
const FormatVersion = 1

// Manifest is manifest.json, the last entry of the archive.
type Manifest struct {
	Format          int               `json:"format"`
	Version         string            `json:"version"`
	CreatedAt       string            `json:"created_at"`
	Dialect         string            `json:"dialect"`
	SchemaVersion   int               `json:"schema_version"`
	Tables          map[string]int64  `json:"tables"`
	Repositories    int               `json:"repositories"`
	IncludeArtifact bool              `json:"include_artifacts"`
	MasterKey       bool              `json:"master_key"`
	Config          bool              `json:"config"`
	Files           map[string]string `json:"files"` // archive path -> sha256
}

// DumpOptions configures Dump.
type DumpOptions struct {
	Store            *store.Store
	Engine           *gitengine.Engine
	Blobs            blob.Store
	DataDir          string
	ConfigFile       string // the effective config file, "" when none
	Version          string
	Output           string // archive path
	IncludeArtifacts bool
	IncludeMasterKey bool
	// Repos lists (owner ID, repo ID) of every Repository to copy.
	Repos [][2]string
	Warn  io.Writer
	Now   func() time.Time
}

type archiveWriter struct {
	tw    *tar.Writer
	man   *Manifest
	mtime time.Time
}

func (a *archiveWriter) addBytes(name string, data []byte) error {
	h := sha256.Sum256(data)
	a.man.Files[name] = hex.EncodeToString(h[:])
	if err := a.tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), ModTime: a.mtime, Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err := a.tw.Write(data)
	return err
}

// addReader streams size bytes from r (the size must be exact: the tar header is written first).
func (a *archiveWriter) addReader(name string, r io.Reader, size int64, mode int64) error {
	if err := a.tw.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: size, ModTime: a.mtime, Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(a.tw, h), io.LimitReader(r, size))
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("%s: file changed while being read", name)
	}
	a.man.Files[name] = hex.EncodeToString(h.Sum(nil))
	return nil
}

// Dump writes clawhammer-dump-<timestamp>.tar.zst-style archive to opts.Output.
func Dump(ctx context.Context, o DumpOptions) (*Manifest, error) {
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	tmp := o.Output + ".partial"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	zw, err := zstd.NewWriter(f)
	if err != nil {
		return nil, err
	}
	t0 := now().UTC()
	man := &Manifest{Format: FormatVersion, Version: o.Version, CreatedAt: t0.Format(time.RFC3339), Dialect: string(o.Store.Dialect),
		Tables: map[string]int64{}, Files: map[string]string{}, IncludeArtifact: o.IncludeArtifacts}
	aw := &archiveWriter{tw: tar.NewWriter(zw), man: man, mtime: t0}

	if err := dumpDatabase(ctx, o, aw); err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	for _, r := range o.Repos {
		if err := dumpRepo(o, aw, r[0], r[1]); err != nil {
			return nil, fmt.Errorf("repository %s: %w", r[1], err)
		}
		man.Repositories++
	}
	if err := dumpBlobs(ctx, o, aw); err != nil {
		return nil, fmt.Errorf("blobs: %w", err)
	}
	if o.ConfigFile != "" {
		if b, err := os.ReadFile(o.ConfigFile); err == nil {
			if err := aw.addBytes("config/clawhammer.toml", b); err != nil {
				return nil, err
			}
			man.Config = true
		}
	}
	if o.IncludeMasterKey {
		b, err := os.ReadFile(filepath.Join(o.DataDir, "master.key"))
		if err != nil {
			return nil, fmt.Errorf("master key: %w", err)
		}
		if o.Warn != nil {
			fmt.Fprintln(o.Warn, "warning: the archive contains master.key; anyone holding it can decrypt every Secret. Store it like a password.")
		}
		if err := aw.addBytes("master.key", b); err != nil {
			return nil, err
		}
		man.MasterKey = true
	}
	mb, _ := json.MarshalIndent(man, "", "  ")
	if err := aw.tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(mb)), ModTime: t0, Typeflag: tar.TypeReg}); err != nil {
		return nil, err
	}
	if _, err := aw.tw.Write(mb); err != nil {
		return nil, err
	}
	if err := aw.tw.Close(); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if err := f.Sync(); err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, o.Output); err != nil {
		return nil, err
	}
	ok = true
	return man, nil
}

// dumpDatabase exports every table inside one read transaction so the export is a consistent snapshot.
func dumpDatabase(ctx context.Context, o DumpOptions, aw *archiveWriter) error {
	opts := &sql.TxOptions{ReadOnly: true}
	if o.Store.Dialect == store.Postgres {
		opts.Isolation = sql.LevelRepeatableRead
	} else {
		opts = nil
	}
	tx, err := o.Store.DB.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	order, _, err := tables(ctx, tx, o.Store.Dialect)
	if err != nil {
		return err
	}
	var sv sql.NullInt64
	_ = tx.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&sv)
	aw.man.SchemaVersion = int(sv.Int64)
	for _, t := range order {
		tf, err := os.CreateTemp(o.DataDir, ".dump-table-*")
		if err != nil {
			return err
		}
		n, err := exportTable(ctx, tx, o.Store.Dialect, t, tf)
		if err == nil {
			var fi os.FileInfo
			if fi, err = tf.Stat(); err == nil {
				if _, err = tf.Seek(0, io.SeekStart); err == nil {
					err = aw.addReader("db/"+t+".jsonl", tf, fi.Size(), 0o600)
				}
			}
		}
		_ = tf.Close()
		_ = os.Remove(tf.Name())
		if err != nil {
			return fmt.Errorf("%s: %w", t, err)
		}
		aw.man.Tables[t] = n
	}
	return nil
}

type snapFile struct {
	rel  string
	size int64
	mode fs.FileMode
}

// snapshotRepo records, under the ref lock, the content of every ref file and the list of object files.
// Accepted packs are immutable, so after the lock is released the object files can be copied at leisure;
// if maintenance removed one meanwhile the snapshot is retaken.
func snapshotRepo(o DumpOptions, ownerID, repoID string) (refs map[string][]byte, objs []snapFile, err error) {
	root := o.Engine.RepoPath(ownerID, repoID)
	err = o.Engine.WithRefLock(ownerID, repoID, func() error {
		refs, objs = map[string][]byte{}, nil
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "objects/quarantine" {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			if strings.HasPrefix(rel, "objects/") {
				fi, err := d.Info()
				if err != nil {
					return err
				}
				objs = append(objs, snapFile{rel, fi.Size(), fi.Mode().Perm()})
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			refs[rel] = b
			return nil
		})
	})
	return
}

func dumpRepo(o DumpOptions, aw *archiveWriter, ownerID, repoID string) error {
	root := o.Engine.RepoPath(ownerID, repoID)
	prefix := "repos/" + ownerID + "/" + repoID + ".git/"
	for attempt := 0; ; attempt++ {
		refs, objs, err := snapshotRepo(o, ownerID, repoID)
		if err != nil {
			return err
		}
		// Copy objects into a side list first so a vanished file restarts cleanly before anything is written.
		missing := false
		for _, f := range objs {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f.rel))); err != nil {
				missing = true
				break
			}
		}
		if missing && attempt < 5 {
			continue
		}
		for _, f := range objs {
			fh, err := os.Open(filepath.Join(root, filepath.FromSlash(f.rel)))
			if err != nil {
				return err
			}
			err = aw.addReader(prefix+f.rel, fh, f.size, 0o600)
			_ = fh.Close()
			if err != nil {
				return err
			}
		}
		for rel, b := range refs {
			if err := aw.addBytes(prefix+rel, b); err != nil {
				return err
			}
		}
		return nil
	}
}

func dumpBlobs(ctx context.Context, o DumpOptions, aw *archiveWriter) error {
	if o.Blobs == nil {
		return nil
	}
	prefixes := []string{"releases/"}
	if o.IncludeArtifacts {
		prefixes = append(prefixes, "artifacts/", "logs/")
	}
	for _, p := range prefixes {
		items, err := o.Blobs.List(ctx, p)
		if err != nil {
			return err
		}
		for _, it := range items {
			rc, err := o.Blobs.Open(ctx, it.Key, 0, -1)
			if err != nil {
				return err
			}
			err = aw.addReader("blobs/"+it.Key, rc, it.Size, 0o600)
			_ = rc.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", it.Key, err)
			}
		}
	}
	return nil
}
