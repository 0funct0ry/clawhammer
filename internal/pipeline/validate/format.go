package validate

import (
	"fmt"
	"strings"
)

// Text renders results as `file:line:col: code: message` lines with indented hints.
func Text(rs []*Result) string {
	var b strings.Builder
	for _, r := range rs {
		for _, d := range r.Errors {
			fmt.Fprintf(&b, "%s:%d:%d: %s: %s\n", d.File, d.Line, d.Col, d.Code, d.Message)
			if d.Hint != "" {
				fmt.Fprintf(&b, "    hint: %s\n", d.Hint)
			}
		}
		for _, d := range r.Warnings {
			fmt.Fprintf(&b, "%s:%d:%d: warning: %s: %s\n", d.File, d.Line, d.Col, d.Code, d.Message)
			if d.Hint != "" {
				fmt.Fprintf(&b, "    hint: %s\n", d.Hint)
			}
		}
	}
	return b.String()
}

// HasErrors reports whether any file has an error.
func HasErrors(rs []*Result) bool {
	for _, r := range rs {
		if len(r.Errors) > 0 {
			return true
		}
	}
	return false
}
