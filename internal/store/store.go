// Package store opens SQLite or Postgres, runs migrations and holds the
// hand-written query layer (SPEC §5, §5.6). No ORM.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // Postgres driver
	_ "modernc.org/sqlite"             // SQLite driver (pure Go)
)

// Dialect names a supported SQL dialect.
type Dialect string

// Supported dialects.
const (
	SQLite   Dialect = "sqlite"
	Postgres Dialect = "postgres"
)

// Store is an open database plus its dialect.
type Store struct {
	DB      *sql.DB
	Dialect Dialect

	eventHook atomic.Pointer[func()]
}

// SetEventHook registers f, called (non-blocking expected) after a commit that appended Events (M16 bus kick).
func (s *Store) SetEventHook(f func()) { s.eventHook.Store(&f) }

func (s *Store) kickEvents() {
	if f := s.eventHook.Load(); f != nil {
		(*f)()
	}
}

// DefaultURL is the SQLite URL inside dataDir.
func DefaultURL(dataDir string) string {
	return "sqlite://" + filepath.Join(dataDir, "clawhammer.db")
}

// Open connects to the database in rawURL ("sqlite://path" or "postgres://…").
func Open(ctx context.Context, rawURL string, maxOpen int) (*Store, error) {
	if maxOpen <= 0 {
		maxOpen = 8
	}
	var s Store
	switch {
	case strings.HasPrefix(rawURL, "sqlite://"):
		path := strings.TrimPrefix(rawURL, "sqlite://")
		if path == "" {
			return nil, errors.New("sqlite url has no path")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, err
		}
		q := url.Values{}
		for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(1)", "synchronous(NORMAL)"} {
			q.Add("_pragma", p)
		}
		// Transactions begin IMMEDIATE: a deferred one that reads and then writes can fail with
		// SQLITE_BUSY_SNAPSHOT, which the busy timeout cannot retry (concurrent Runners hit this).
		q.Set("_txlock", "immediate")
		db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
		if err != nil {
			return nil, err
		}
		s = Store{DB: db, Dialect: SQLite}
	case strings.HasPrefix(rawURL, "postgres://"), strings.HasPrefix(rawURL, "postgresql://"):
		db, err := sql.Open("pgx", rawURL)
		if err != nil {
			return nil, err
		}
		s = Store{DB: db, Dialect: Postgres}
	default:
		return nil, fmt.Errorf("unsupported database url scheme (want sqlite:// or postgres://)")
	}
	s.DB.SetMaxOpenConns(maxOpen)
	if err := s.DB.PingContext(ctx); err != nil {
		_ = s.DB.Close()
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return &s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.DB.Close() }

// Ping checks connectivity.
func (s *Store) Ping(ctx context.Context) error { return s.DB.PingContext(ctx) }

// Rebind converts "?" placeholders to "$n" for Postgres.
func (s *Store) Rebind(q string) string {
	if s.Dialect != Postgres {
		return q
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
		} else {
			b.WriteByte(q[i])
		}
	}
	return b.String()
}

// DBTX is satisfied by *sql.DB and *sql.Tx.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Tx runs fn in a transaction, committing on nil and rolling back otherwise.
func (s *Store) Tx(ctx context.Context, fn func(q *Q) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	q := &Q{s: s, db: tx, wrote: new(bool)}
	if err := fn(q); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if *q.wrote {
		s.kickEvents()
	}
	return nil
}

// Q returns a query handle on the pool (no transaction).
func (s *Store) Q() *Q { return &Q{s: s, db: s.DB} }

// Q is the query layer bound to a pool or a transaction.
type Q struct {
	s     *Store
	db    DBTX
	wrote *bool // set when an Event was appended inside a transaction
}

func (q *Q) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return q.db.ExecContext(ctx, q.s.Rebind(query), args...)
}

func (q *Q) row(ctx context.Context, query string, args ...any) *sql.Row {
	return q.db.QueryRowContext(ctx, q.s.Rebind(query), args...)
}

func (q *Q) rows(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return q.db.QueryContext(ctx, q.s.Rebind(query), args...)
}

// ts converts a time for use as a query argument in this dialect.
func (q *Q) ts(t time.Time) any {
	t = t.UTC()
	if q.s.Dialect == Postgres {
		return t
	}
	return t.Format(time.RFC3339Nano)
}

func (q *Q) tsPtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return q.ts(*t)
}

// Time scans TEXT (SQLite) or TIMESTAMPTZ (Postgres) into a time.Time.
type Time struct{ T time.Time }

// Scan implements sql.Scanner.
func (t *Time) Scan(v any) error {
	switch x := v.(type) {
	case time.Time:
		t.T = x.UTC()
	case string:
		p, err := time.Parse(time.RFC3339Nano, x)
		if err != nil {
			return err
		}
		t.T = p.UTC()
	case []byte:
		return t.Scan(string(x))
	case nil:
		t.T = time.Time{}
	default:
		return fmt.Errorf("cannot scan %T into Time", v)
	}
	return nil
}

// NullTime scans a nullable timestamp.
type NullTime struct{ T *time.Time }

// Scan implements sql.Scanner.
func (n *NullTime) Scan(v any) error {
	if v == nil {
		n.T = nil
		return nil
	}
	var t Time
	if err := t.Scan(v); err != nil {
		return err
	}
	n.T = &t.T
	return nil
}

// IsUniqueViolation reports whether err is a unique-constraint failure.
func IsUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code == "23505"
	}
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// Bool converts a bool to the 0/1 integer used in both dialects.
func Bool(b bool) int {
	if b {
		return 1
	}
	return 0
}
