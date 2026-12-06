package app

import (
	"archive/tar"
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// dumpTables returns every db/<table>.jsonl of an archive as sorted lines, so dumps of two instances compare.
func dumpTables(t *testing.T, path string) map[string][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := zstd.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string][]string{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(h.Name, "db/") {
			b, _ := io.ReadAll(tr)
			lines := strings.Split(strings.TrimSpace(string(b)), "\n")
			sort.Strings(lines[1:])
			out[h.Name] = lines
		}
	}
}

func restoreCfg(t *testing.T, dbURL string) *config.Config {
	t.Helper()
	cfg, err := config.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.DataDir = t.TempDir()
	cfg.Database.URL = dbURL
	return cfg
}

func TestDumpRestoreRoundTrip(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public", "readme": true}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/repos/sarah/atlas/issues", map[string]any{"title": "first", "body": "hello"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	ctx := context.Background()
	archive := filepath.Join(t.TempDir(), "d.tar.zst")
	var out, warn strings.Builder
	if err := Dump(ctx, e.cfg, e.dep.Store, DumpOptions{Output: archive, Version: "t1"}, &out, &warn); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(warn.String(), "master.key") {
		t.Fatal("master.key must not be included by default")
	}

	targets := map[string]func(t *testing.T) string{
		"sqlite": func(t *testing.T) string { return "sqlite://" + filepath.Join(t.TempDir(), "r.db") },
	}
	if pg := os.Getenv("CLAWHAMMER_TEST_POSTGRES_URL"); pg != "" {
		targets["postgres"] = func(t *testing.T) string {
			admin, err := store.Open(ctx, pg, 1)
			if err != nil {
				t.Fatal(err)
			}
			schema := "r_" + domain.NewID()
			if _, err := admin.DB.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _, _ = admin.DB.Exec(`DROP SCHEMA "` + schema + `" CASCADE`); _ = admin.Close() })
			sep := "?"
			if strings.Contains(pg, "?") {
				sep = "&"
			}
			return pg + sep + "search_path=" + schema
		}
	}
	for name, mk := range targets {
		t.Run(name, func(t *testing.T) {
			cfg := restoreCfg(t, mk(t))
			var rout, rwarn strings.Builder
			if err := Restore(ctx, cfg, RestoreOptions{Archive: archive, ConfigPath: filepath.Join(t.TempDir(), "c.toml")}, &rout, &rwarn); err != nil {
				t.Fatal(err, rout.String())
			}
			if !strings.Contains(rwarn.String(), "no master.key") {
				t.Fatal("restore must warn when the archive has no master.key")
			}
			// A second restore into the now populated instance is refused without --force.
			if err := Restore(ctx, cfg, RestoreOptions{Archive: archive}, &rout, &rwarn); err == nil {
				t.Fatal("restore over data must be refused")
			}
			st, err := OpenStore(ctx, cfg, false)
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			archive2 := filepath.Join(t.TempDir(), "d2.tar.zst")
			if err := Dump(ctx, cfg, st, DumpOptions{Output: archive2, Version: "t1"}, &out, &warn); err != nil {
				t.Fatal(err)
			}
			a, b := dumpTables(t, archive), dumpTables(t, archive2)
			if len(a) == 0 || len(a) != len(b) {
				t.Fatalf("table sets differ: %d vs %d", len(a), len(b))
			}
			for tbl, rows := range a {
				if strings.Join(rows, "\n") != strings.Join(b[tbl], "\n") {
					t.Fatalf("%s differs after restore:\n%v\n%v", tbl, rows, b[tbl])
				}
			}
			// The restored Repository is intact and passes the in-tree fsck.
			r, err := st.Q().RepoByPath(ctx, "sarah", "atlas")
			if err != nil {
				t.Fatal(err)
			}
			eng := gitengine.New(filepath.Join(cfg.Server.DataDir, "repos"), gitLimits(cfg))
			rep, err := eng.Fsck(r.OwnerID, r.ID)
			if err != nil || !rep.OK() || rep.Refs == 0 {
				t.Fatalf("restored repository: %+v %v", rep, err)
			}
		})
	}
}

func TestRestoreRejectsCorruptArchive(t *testing.T) {
	e := newEnv(t, "invite")
	e.setup()
	archive := filepath.Join(t.TempDir(), "d.tar.zst")
	var out, warn strings.Builder
	if err := Dump(context.Background(), e.cfg, e.dep.Store, DumpOptions{Output: archive}, &out, &warn); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(archive)
	b = b[:len(b)/2]
	_ = os.WriteFile(archive, b, 0o600)
	cfg := restoreCfg(t, "sqlite://"+filepath.Join(t.TempDir(), "r.db"))
	if err := Restore(context.Background(), cfg, RestoreOptions{Archive: archive}, &out, &warn); err == nil {
		t.Fatal("truncated archive must fail")
	}
}
