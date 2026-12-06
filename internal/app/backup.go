package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/0funct0ry/clawhammer/internal/backup"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// DumpOptions are the `clawhammer dump` flags.
type DumpOptions struct {
	Output           string
	IncludeArtifacts bool
	IncludeMasterKey bool
	Version          string
}

// Dump writes a backup archive (SPEC §20.1) and prints where it went.
func Dump(ctx context.Context, cfg *config.Config, st *store.Store, o DumpOptions, out, warn io.Writer) error {
	blobs, err := NewBlobStore(cfg)
	if err != nil {
		return err
	}
	eng := gitengine.New(filepath.Join(cfg.Server.DataDir, "repos"), gitLimits(cfg))
	path := o.Output
	if path == "" {
		path = "clawhammer-dump-" + time.Now().UTC().Format("20060102T150405Z") + ".tar.zst"
	} else if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		path = filepath.Join(path, "clawhammer-dump-"+time.Now().UTC().Format("20060102T150405Z")+".tar.zst")
	}
	man, err := backup.Dump(ctx, backup.DumpOptions{
		Store: st, Engine: eng, Blobs: blobs, DataDir: cfg.Server.DataDir, ConfigFile: cfg.File, Version: o.Version,
		Output: path, IncludeArtifacts: o.IncludeArtifacts, IncludeMasterKey: o.IncludeMasterKey, Repos: eng.Dirs(), Warn: warn,
	})
	if err != nil {
		return err
	}
	var rows int64
	for _, n := range man.Tables {
		rows += n
	}
	fmt.Fprintf(out, "Wrote %s (%d tables, %d rows, %d Repositories)\n", path, len(man.Tables), rows, man.Repositories)
	return nil
}

// RestoreOptions are the `clawhammer restore` flags.
type RestoreOptions struct {
	Archive    string
	ConfigPath string
	Force      bool
	Version    string
}

// Restore rebuilds this instance from an archive; cfg must point at an empty data directory and database,
// which may use a different SQL dialect than the dump (SQLite to Postgres and back).
func Restore(ctx context.Context, cfg *config.Config, o RestoreOptions, out, warn io.Writer) error {
	st, err := OpenStore(ctx, cfg, true)
	if err != nil {
		return err
	}
	defer st.Close()
	blobs, err := NewBlobStore(cfg)
	if err != nil {
		return err
	}
	res, err := backup.Restore(ctx, backup.RestoreOptions{Archive: o.Archive, Store: st, Blobs: blobs, DataDir: cfg.Server.DataDir,
		ConfigPath: o.ConfigPath, Force: o.Force, Version: o.Version, Warn: warn})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Restored %d rows and %d Repositories from a %s dump made by %s\n", res.Rows, res.Manifest.Repositories, res.Manifest.Dialect, res.Manifest.Version)
	if res.ConfigPath != "" {
		fmt.Fprintf(out, "Config file written to %s\n", res.ConfigPath)
	}
	return nil
}
