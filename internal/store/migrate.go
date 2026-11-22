package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Migration is one forward-only schema step.
type Migration struct {
	Version int
	Name    string
	SQL     string
}

// MigrationStatus describes one migration for `migrate status`.
type MigrationStatus struct {
	Version   int
	Name      string
	Applied   bool
	AppliedAt time.Time
}

// loadMigrations reads NNNN_name.sql with optional .sqlite.sql / .postgres.sql
// overrides (SPEC §5.6). The token {{ts}} expands to TEXT (SQLite) or
// TIMESTAMPTZ (Postgres) so most migrations need no override.
func loadMigrations(d Dialect) ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, e := range entries {
		b, err := migrationFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return nil, err
		}
		files[e.Name()] = string(b)
	}
	var out []Migration
	for name, body := range files {
		base := strings.TrimSuffix(name, ".sql")
		if strings.HasSuffix(base, ".sqlite") || strings.HasSuffix(base, ".postgres") {
			continue
		}
		if o, ok := files[base+"."+string(d)+".sql"]; ok {
			body = o
		}
		var v int
		var n string
		if _, err := fmt.Sscanf(base, "%d_%s", &v, &n); err != nil {
			return nil, fmt.Errorf("bad migration name %q", name)
		}
		ts := "TEXT"
		if d == Postgres {
			ts = "TIMESTAMPTZ"
		}
		out = append(out, Migration{Version: v, Name: n, SQL: strings.ReplaceAll(body, "{{ts}}", ts)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

func (s *Store) ensureMigrationTable(ctx context.Context) error {
	ts := "TEXT"
	if s.Dialect == Postgres {
		ts = "TIMESTAMPTZ"
	}
	_, err := s.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at `+ts+` NOT NULL)`)
	return err
}

// MigrationStatus lists every known migration and whether it is applied.
func (s *Store) MigrationStatus(ctx context.Context) ([]MigrationStatus, error) {
	if err := s.ensureMigrationTable(ctx); err != nil {
		return nil, err
	}
	ms, err := loadMigrations(s.Dialect)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT version, applied_at FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applied := map[int]time.Time{}
	for rows.Next() {
		var v int
		var t Time
		if err := rows.Scan(&v, &t); err != nil {
			return nil, err
		}
		applied[v] = t.T
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]MigrationStatus, 0, len(ms))
	for _, m := range ms {
		at, ok := applied[m.Version]
		out = append(out, MigrationStatus{Version: m.Version, Name: m.Name, Applied: ok, AppliedAt: at})
	}
	return out, nil
}

// Pending returns the number of unapplied migrations.
func (s *Store) Pending(ctx context.Context) (int, error) {
	st, err := s.MigrationStatus(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, m := range st {
		if !m.Applied {
			n++
		}
	}
	return n, nil
}

// Up applies every pending migration, each in its own transaction, and
// returns the versions it applied.
func (s *Store) Up(ctx context.Context) ([]int, error) {
	st, err := s.MigrationStatus(ctx)
	if err != nil {
		return nil, err
	}
	ms, err := loadMigrations(s.Dialect)
	if err != nil {
		return nil, err
	}
	done := map[int]bool{}
	for _, m := range st {
		done[m.Version] = m.Applied
	}
	var applied []int
	for _, m := range ms {
		if done[m.Version] {
			continue
		}
		err := s.Tx(ctx, func(q *Q) error {
			for _, stmt := range splitStatements(m.SQL) {
				if _, err := q.db.ExecContext(ctx, stmt); err != nil {
					return fmt.Errorf("migration %04d_%s: %w", m.Version, m.Name, err)
				}
			}
			_, err := q.exec(ctx, `INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
				m.Version, m.Name, q.ts(time.Now()))
			return err
		})
		if err != nil {
			return applied, err
		}
		applied = append(applied, m.Version)
	}
	return applied, nil
}

// splitStatements splits a migration on ";" at end of line (no procedural SQL
// is used in migrations, so this is sufficient) and drops comment-only chunks.
func splitStatements(sqlText string) []string {
	var out []string
	for _, part := range strings.Split(sqlText, ";\n") {
		var keep []string
		for _, ln := range strings.Split(part, "\n") {
			if strings.HasPrefix(strings.TrimSpace(ln), "--") {
				continue
			}
			keep = append(keep, ln)
		}
		if p := strings.TrimSpace(strings.Join(keep, "\n")); p != "" {
			out = append(out, strings.TrimSuffix(p, ";"))
		}
	}
	return out
}
