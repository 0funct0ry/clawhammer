// Package render prints failure bundles for the terminal (M15).
package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/failures"
)

// Text writes one line per finding grouped by Job with a header, summary line last.
// color adds ANSI colour to the severity (off for pipes, --no-color and NO_COLOR).
func Text(w io.Writer, b *failures.RunBundle, color bool) {
	paint := func(sev string) string {
		pad := fmt.Sprintf("%-7s", sev)
		if !color {
			return pad
		}
		switch sev {
		case failures.SevError:
			return "\x1b[31m" + pad + "\x1b[0m"
		case failures.SevWarning:
			return "\x1b[33m" + pad + "\x1b[0m"
		}
		return "\x1b[2m" + pad + "\x1b[0m"
	}
	for _, j := range b.Jobs {
		if len(j.Failures) == 0 {
			continue
		}
		head := j.Key
		if len(j.Matrix) > 0 {
			head += " " + matrixLabel(j.Matrix)
		}
		fmt.Fprintf(w, "%s (%s)\n", head, j.Conclusion)
		for _, f := range j.Failures {
			loc := f.Path
			if loc != "" && f.Line > 0 {
				loc = fmt.Sprintf("%s:%d", f.Path, f.Line)
			}
			what := f.Test
			if what == "" {
				what = f.Rule
			}
			parts := []string{paint(f.Severity), loc, what, oneLine(f.Message)}
			line := strings.Join(nonEmpty(parts[:1], parts[1:]), "  ")
			if f.FirstSeenRun == b.Run.Number {
				line += "  [new]"
			} else if f.FirstSeenRun > 0 {
				line += fmt.Sprintf("  [seen before #%d]", f.FirstSeenRun)
			}
			fmt.Fprintln(w, "  "+line)
		}
	}
	s := b.Summary
	fmt.Fprintf(w, "%d failed, %d errors, %d warnings, %d notes", s.Failed, s.Errors, s.Warnings, s.Notes)
	if s.Truncated > 0 {
		fmt.Fprintf(w, " (%d more not shown)", s.Truncated)
	}
	fmt.Fprintln(w)
}

func nonEmpty(first, rest []string) []string {
	out := append([]string(nil), first...)
	for _, r := range rest {
		if r != "" {
			out = append(out, r)
		}
	}
	return out
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func matrixLabel(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := range keys {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + m[k]
	}
	return "[" + strings.Join(parts, " ") + "]"
}
