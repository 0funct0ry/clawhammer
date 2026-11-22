// Package output formats CLI results: human tables, --json and a small --jq
// (path expressions: `.a.b`, `.[0]`, `.[]`, chained; SPEC §18).
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Options select the output mode of a client command.
type Options struct {
	JSON bool
	JQ   string
}

// Print writes v as JSON/jq when requested, otherwise calls human.
func Print(w io.Writer, o Options, v any, human func(io.Writer)) error {
	if o.JQ == "" && !o.JSON {
		human(w)
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var generic any
	if err := json.Unmarshal(b, &generic); err != nil {
		return err
	}
	if o.JQ != "" {
		results, err := Jq(generic, o.JQ)
		if err != nil {
			return err
		}
		for _, r := range results {
			if s, ok := r.(string); ok {
				fmt.Fprintln(w, s)
				continue
			}
			rb, _ := json.Marshal(r)
			fmt.Fprintln(w, string(rb))
		}
		return nil
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(generic)
}

// Table writes aligned columns.
func Table(w io.Writer, header []string, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	_ = tw.Flush()
}

// Jq evaluates a path-only jq expression against decoded JSON.
func Jq(v any, expr string) ([]any, error) {
	expr = strings.TrimSpace(expr)
	if !strings.HasPrefix(expr, ".") {
		return nil, fmt.Errorf("unsupported jq expression %q (only path expressions such as .repos[].name)", expr)
	}
	cur := []any{v}
	i := 1
	for i < len(expr) {
		switch expr[i] {
		case '.':
			i++
		case '[':
			j := strings.IndexByte(expr[i:], ']')
			if j < 0 {
				return nil, fmt.Errorf("unterminated [ in %q", expr)
			}
			idx := expr[i+1 : i+j]
			i += j + 1
			var next []any
			for _, c := range cur {
				arr, ok := c.([]any)
				if !ok {
					return nil, fmt.Errorf("cannot index %T with [%s]", c, idx)
				}
				if idx == "" {
					next = append(next, arr...)
					continue
				}
				n, err := strconv.Atoi(idx)
				if err != nil || n < -len(arr) || n >= len(arr) {
					next = append(next, nil)
					continue
				}
				if n < 0 {
					n += len(arr)
				}
				next = append(next, arr[n])
			}
			cur = next
		default:
			j := i
			for j < len(expr) && expr[j] != '.' && expr[j] != '[' {
				j++
			}
			key := expr[i:j]
			i = j
			var next []any
			for _, c := range cur {
				m, ok := c.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("cannot read .%s of %T", key, c)
				}
				next = append(next, m[key])
			}
			cur = next
		}
	}
	return cur, nil
}
