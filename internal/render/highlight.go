// Package render turns repository files into safe HTML: class-based syntax
// highlighting (chroma) and sanitised Markdown (goldmark + bluemonday), SPEC §8.2.
package render

import (
	"bytes"
	"html"
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// Highlight limits (SPEC §8.2): larger files are shown raw.
const (
	MaxHighlightBytes = 1 << 20
	MaxHighlightLines = 20000
)

// Highlighted is the result of Highlight.
type Highlighted struct {
	Lines []string // one HTML string per line (spans only, already escaped)
	Lang  string   // detected language name, empty for plain text
	Raw   bool     // true when highlighting was skipped (too large)
}

var lineFormatter = chtml.New(chtml.WithClasses(true), chtml.PreventSurroundingPre(true))

func escapeLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = html.EscapeString(l)
	}
	return out
}

func splitText(content string) []string {
	if content == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(content, "\n"), "\n")
}

// Highlight returns per-line highlighted HTML for a file.
func Highlight(filename, content string) Highlighted {
	lines := splitText(content)
	if len(content) > MaxHighlightBytes || len(lines) > MaxHighlightLines {
		return Highlighted{Lines: escapeLines(lines), Raw: true}
	}
	lex := lexers.Match(filepath.Base(filename))
	if lex == nil {
		return Highlighted{Lines: escapeLines(lines)}
	}
	lex = chroma.Coalesce(lex)
	it, err := lex.Tokenise(nil, strings.TrimSuffix(content, "\n"))
	if err != nil {
		return Highlighted{Lines: escapeLines(lines)}
	}
	out := make([]string, 0, len(lines))
	for _, toks := range chroma.SplitTokensIntoLines(it.Tokens()) {
		var buf bytes.Buffer
		if err := lineFormatter.Format(&buf, styles.Fallback, chroma.Literator(trimNewline(toks)...)); err != nil {
			return Highlighted{Lines: escapeLines(lines)}
		}
		out = append(out, buf.String())
	}
	// Tokenising an empty last line can drop it; keep the line count identical to the text.
	for len(out) < len(lines) {
		out = append(out, "")
	}
	return Highlighted{Lines: out[:len(lines)], Lang: lex.Config().Name}
}

func trimNewline(toks []chroma.Token) []chroma.Token {
	if n := len(toks); n > 0 {
		last := toks[n-1]
		if strings.HasSuffix(last.Value, "\n") {
			last.Value = strings.TrimSuffix(last.Value, "\n")
			toks = append(append([]chroma.Token{}, toks[:n-1]...), last)
		}
	}
	return toks
}

// CSS returns the class stylesheet for both themes: the light style as the
// default, and the dark style under :root[data-theme="dark"] and, when the user
// follows the system theme, under prefers-color-scheme: dark.
func CSS(light, dark string) string {
	rules := func(name, scope string) string {
		f := chtml.New(chtml.WithClasses(true))
		var b bytes.Buffer
		_ = f.WriteCSS(&b, styles.Get(name))
		var out strings.Builder
		for _, l := range strings.Split(b.String(), "\n") {
			if i := strings.Index(l, ".chroma"); i >= 0 && strings.Contains(l, "{") {
				out.WriteString(scope + strings.TrimSpace(l[i:]) + "\n")
			}
		}
		return out.String()
	}
	// A token class the dark style leaves unset must not keep the light style's colour on the dark
	// background (for example GitHub's NameOther is dark grey in light mode and unset in dark mode).
	resets := func(scope string) string {
		have := map[string]bool{}
		for _, l := range strings.Split(rules(dark, ""), "\n") {
			if sel, _, ok := strings.Cut(l, " {"); ok {
				have[sel] = true
			}
		}
		var out strings.Builder
		for _, l := range strings.Split(rules(light, ""), "\n") {
			sel, body, ok := strings.Cut(l, " {")
			if ok && sel != ".chroma" && !have[sel] && strings.Contains(body, "color:") && !strings.Contains(body, "background-color") {
				out.WriteString(scope + sel + " { color: inherit }\n")
			}
		}
		return out.String()
	}
	var buf strings.Builder
	buf.WriteString(rules(light, ""))
	sys := `:root:not([data-theme="light"]) `
	buf.WriteString("@media (prefers-color-scheme: dark){\n" + resets(sys) + rules(dark, sys) + "}\n")
	buf.WriteString(resets(`:root[data-theme="dark"] `) + rules(dark, `:root[data-theme="dark"] `))
	return buf.String()
}
