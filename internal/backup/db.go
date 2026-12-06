// Package backup implements `clawhammer dump` and `clawhammer restore` (SPEC §20.1): a dialect-neutral
// logical database export (JSON Lines per table), bare Repositories copied under a brief ref lock, blobs,
// the effective config file and a checksummed manifest, in one .tar.zst archive.
package backup

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// column describes one table column as the catalog reports it.
type column struct{ Name, Type string }

func (c column) isTime() bool { return strings.Contains(strings.ToLower(c.Type), "timestamp") }

// skipTable reports tables that are bookkeeping or derived (rebuilt after restore).
func skipTable(name string) bool {
	return name == "schema_migrations" || strings.HasPrefix(name, "sqlite_") || strings.HasPrefix(name, "issue_search")
}

// tables lists the base tables to export in dependency order (parents before children) and the set of
// tables whose rows may reference each other (self or cyclic foreign keys), which need retry loading.
func tables(ctx context.Context, q queryer, d store.Dialect) (order []string, cyclic map[string]bool, err error) {
	var names []string
	var rows *sql.Rows
	if d == store.Postgres {
		rows, err = q.QueryContext(ctx, `SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'`)
	} else {
		rows, err = q.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	}
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, nil, err
		}
		if !skipTable(n) {
			names = append(names, n)
		}
	}
	rows.Close()
	sort.Strings(names)
	deps := map[string]map[string]bool{} // child -> parents
	for _, n := range names {
		deps[n] = map[string]bool{}
	}
	if d == store.Postgres {
		r, err := q.QueryContext(ctx, `SELECT DISTINCT tc.table_name, ccu.table_name
FROM information_schema.table_constraints tc
JOIN information_schema.constraint_column_usage ccu ON tc.constraint_name = ccu.constraint_name AND tc.constraint_schema = ccu.constraint_schema
WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = current_schema()`)
		if err != nil {
			return nil, nil, err
		}
		for r.Next() {
			var child, parent string
			if err := r.Scan(&child, &parent); err != nil {
				r.Close()
				return nil, nil, err
			}
			if deps[child] != nil && deps[parent] != nil {
				deps[child][parent] = true
			}
		}
		r.Close()
	} else {
		for _, n := range names {
			r, err := q.QueryContext(ctx, `SELECT "table" FROM pragma_foreign_key_list('`+n+`')`)
			if err != nil {
				return nil, nil, err
			}
			for r.Next() {
				var parent string
				if err := r.Scan(&parent); err != nil {
					r.Close()
					return nil, nil, err
				}
				if deps[parent] != nil {
					deps[n][parent] = true
				}
			}
			r.Close()
		}
	}
	cyclic = map[string]bool{}
	done := map[string]bool{}
	for len(order) < len(names) {
		progressed := false
		for _, n := range names {
			if done[n] {
				continue
			}
			ready := true
			for p := range deps[n] {
				if p != n && !done[p] {
					ready = false
					break
				}
			}
			if ready {
				if deps[n][n] {
					cyclic[n] = true
				}
				done[n] = true
				order = append(order, n)
				progressed = true
			}
		}
		if !progressed { // a cycle between tables: emit the rest by name and load them with retries
			for _, n := range names {
				if !done[n] {
					cyclic[n] = true
					done[n] = true
					order = append(order, n)
				}
			}
		}
	}
	return order, cyclic, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// columns lists a table's columns in order.
func columns(ctx context.Context, q queryer, d store.Dialect, table string) ([]column, error) {
	var rows *sql.Rows
	var err error
	if d == store.Postgres {
		rows, err = q.QueryContext(ctx, `SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1 ORDER BY ordinal_position`, table)
	} else {
		rows, err = q.QueryContext(ctx, `SELECT name, type FROM pragma_table_info('`+table+`') ORDER BY cid`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []column
	for rows.Next() {
		var c column
		if err := rows.Scan(&c.Name, &c.Type); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// tableHeader is the first JSON line of every db/<table>.jsonl file.
type tableHeader struct {
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
}

// exportTable writes the header and one JSON array per row to w and returns the row count. Values are
// normalised to JSON numbers, strings and null; timestamps become RFC3339Nano UTC strings.
func exportTable(ctx context.Context, q queryer, d store.Dialect, table string, w io.Writer) (int64, error) {
	cols, err := columns(ctx, q, d, table)
	if err != nil {
		return 0, err
	}
	names := make([]string, len(cols))
	quoted := make([]string, len(cols))
	for i, c := range cols {
		names[i], quoted[i] = c.Name, quoteIdent(c.Name)
	}
	bw := bufio.NewWriter(w)
	enc := json.NewEncoder(bw)
	if err := enc.Encode(tableHeader{Table: table, Columns: names}); err != nil {
		return 0, err
	}
	rows, err := q.QueryContext(ctx, `SELECT `+strings.Join(quoted, ", ")+` FROM `+quoteIdent(table))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var n int64
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return n, err
		}
		out := make([]any, len(vals))
		for i, v := range vals {
			switch x := v.(type) {
			case time.Time:
				out[i] = x.UTC().Format(time.RFC3339Nano)
			case []byte:
				out[i] = string(x)
			case bool:
				if x {
					out[i] = int64(1)
				} else {
					out[i] = int64(0)
				}
			default:
				out[i] = v
			}
		}
		if err := enc.Encode(out); err != nil {
			return n, err
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return n, err
	}
	return n, bw.Flush()
}

// importTable reads a db/<table>.jsonl stream into the table inside tx. retry loads rows one by one under a
// savepoint and re-attempts failed rows after the others (self-referencing or cyclic tables).
func importTable(ctx context.Context, tx *sql.Tx, s *store.Store, r io.Reader, retry bool) (string, int64, error) {
	dec := json.NewDecoder(bufio.NewReaderSize(r, 1<<20))
	dec.UseNumber()
	var h tableHeader
	if err := dec.Decode(&h); err != nil {
		return "", 0, fmt.Errorf("table header: %w", err)
	}
	target, err := columns(ctx, tx, s.Dialect, h.Table)
	if err != nil {
		return h.Table, 0, err
	}
	if len(target) == 0 {
		return h.Table, 0, fmt.Errorf("table %q does not exist in the target database (restore with the same or a newer clawhammer)", h.Table)
	}
	byName := map[string]column{}
	for _, c := range target {
		byName[c.Name] = c
	}
	tcols := make([]column, len(h.Columns))
	quoted := make([]string, len(h.Columns))
	ph := make([]string, len(h.Columns))
	for i, n := range h.Columns {
		c, ok := byName[n]
		if !ok {
			return h.Table, 0, fmt.Errorf("column %s.%s does not exist in the target database", h.Table, n)
		}
		tcols[i], quoted[i], ph[i] = c, quoteIdent(n), "?"
	}
	stmt, err := tx.PrepareContext(ctx, s.Rebind(`INSERT INTO `+quoteIdent(h.Table)+` (`+strings.Join(quoted, ", ")+`) VALUES (`+strings.Join(ph, ", ")+`)`))
	if err != nil {
		return h.Table, 0, err
	}
	defer stmt.Close()
	var pending [][]any
	var n int64
	insert := func(args []any) error {
		if !retry {
			_, err := stmt.ExecContext(ctx, args...)
			return err
		}
		if _, err := tx.ExecContext(ctx, `SAVEPOINT row_sp`); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, args...); err != nil {
			_, _ = tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT row_sp`)
			return err
		}
		_, err := tx.ExecContext(ctx, `RELEASE SAVEPOINT row_sp`)
		return err
	}
	for dec.More() {
		var raw []any
		if err := dec.Decode(&raw); err != nil {
			return h.Table, n, fmt.Errorf("%s: %w", h.Table, err)
		}
		if len(raw) != len(tcols) {
			return h.Table, n, fmt.Errorf("%s: row has %d values, want %d", h.Table, len(raw), len(tcols))
		}
		args := make([]any, len(raw))
		for i, v := range raw {
			a, err := convert(v, tcols[i], s.Dialect)
			if err != nil {
				return h.Table, n, fmt.Errorf("%s.%s: %w", h.Table, tcols[i].Name, err)
			}
			args[i] = a
		}
		if err := insert(args); err != nil {
			if !retry {
				return h.Table, n, fmt.Errorf("%s: %w", h.Table, err)
			}
			pending = append(pending, args)
			continue
		}
		n++
	}
	for len(pending) > 0 {
		var next [][]any
		for _, args := range pending {
			if err := insert(args); err != nil {
				next = append(next, args)
				continue
			}
			n++
		}
		if len(next) == len(pending) {
			return h.Table, n, fmt.Errorf("%s: %d rows reference rows that are not in the dump", h.Table, len(next))
		}
		pending = next
	}
	return h.Table, n, nil
}

// convert maps a decoded JSON value to the Go value the target column expects.
func convert(v any, c column, d store.Dialect) (any, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i, nil
		}
		return x.Float64()
	case string:
		if d == store.Postgres && c.isTime() {
			t, err := time.Parse(time.RFC3339Nano, x)
			if err != nil {
				return nil, fmt.Errorf("bad timestamp %q", x)
			}
			return t.UTC(), nil
		}
		return x, nil
	}
	return v, nil
}
