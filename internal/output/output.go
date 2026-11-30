// Package output formats CLI results: human tables, --json and a small --jq
// (path expressions: `.a.b`, `.[0]`, `.[]`, chained; SPEC §18).
package output

import (
	"encoding/json"
	"fmt"
	"io"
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
