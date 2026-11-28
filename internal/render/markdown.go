package render

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MarkdownContext tells the renderer where a document lives so relative links
// and images resolve against the current ref.
type MarkdownContext struct {
	Owner string
	Repo  string
	Ref   string
	Dir   string // directory of the document inside the repository, "" for the root
}

var (
	mentionRe = regexp.MustCompile(`(^|[^\w@/])@([a-z0-9][a-z0-9-]{0,38})\b`)
	shaRe     = regexp.MustCompile(`(^|[^\w])([0-9a-f]{40})\b`)
	issueRe   = regexp.MustCompile(`(^|[^\w&/#])#([1-9][0-9]{0,8})\b`)
)

type rewriter struct{ c MarkdownContext }

func (rw rewriter) base() string { return "/" + rw.c.Owner + "/" + rw.c.Repo }

func isAbsolute(dest string) bool {
	if strings.HasPrefix(dest, "#") || strings.HasPrefix(dest, "//") {
		return true
	}
	u, err := url.Parse(dest)
	return err != nil || u.Scheme != ""
}

func (rw rewriter) resolve(dest string) (p string, ok bool) {
	if dest == "" || isAbsolute(dest) {
		return "", false
	}
	suffix := ""
	if i := strings.IndexAny(dest, "?#"); i >= 0 {
		dest, suffix = dest[:i], dest[i:]
	}
	var full string
	if strings.HasPrefix(dest, "/") {
		full = path.Clean(dest)
	} else {
		full = path.Clean(path.Join(rw.c.Dir, dest))
	}
	full = strings.TrimPrefix(full, "/")
	if full == ".." || strings.HasPrefix(full, "../") {
		return "", false
	}
	if full == "." {
		full = ""
	}
	if strings.HasSuffix(dest, "/") && full != "" {
		return "tree:" + full + suffix, true
	}
	return "blob:" + full + suffix, true
}

func (rw rewriter) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var texts []*ast.Text
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			if p, ok := rw.resolve(string(v.Destination)); ok {
				kind, rest := splitKind(p)
				if kind == "tree" {
					v.Destination = []byte(rw.base() + "/tree/" + rw.c.Ref + "/" + rest)
				} else {
					v.Destination = []byte(rw.base() + "/blob/" + rw.c.Ref + "/" + rest)
				}
			}
		case *ast.Image:
			if p, ok := rw.resolve(string(v.Destination)); ok {
				_, rest := splitKind(p)
				v.Destination = []byte(rw.base() + "/raw/" + rw.c.Ref + "/" + rest)
			}
		case *ast.Text:
			if inLinkOrCode(v) {
				return ast.WalkContinue, nil
			}
			if val := v.Segment.Value(src); mentionRe.Match(val) || shaRe.Match(val) || (rw.c.Repo != "" && issueRe.Match(val)) {
				texts = append(texts, v)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, t := range texts {
		rw.autolink(t, src)
	}
}

func splitKind(p string) (kind, rest string) {
	i := strings.Index(p, ":")
	return p[:i], p[i+1:]
}

func inLinkOrCode(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.Link, *ast.AutoLink, *ast.CodeSpan:
			return true
		}
	}
	return false
}

// autolink splits one text node around @slug mentions, #N Issue references and 40-hex SHAs.
func (rw rewriter) autolink(t *ast.Text, src []byte) {
	val := t.Segment.Value(src)
	type hit struct {
		start, end int
		href       string
	}
	var hits []hit
	for _, m := range mentionRe.FindAllSubmatchIndex(val, -1) {
		hits = append(hits, hit{m[4] - 1, m[5], "/" + string(val[m[4]:m[5]])})
	}
	for _, m := range shaRe.FindAllSubmatchIndex(val, -1) {
		hits = append(hits, hit{m[4], m[5], rw.base() + "/commit/" + string(val[m[4]:m[5]])})
	}
	if rw.c.Repo != "" {
		for _, m := range issueRe.FindAllSubmatchIndex(val, -1) {
			hits = append(hits, hit{m[4] - 1, m[5], rw.base() + "/issues/" + string(val[m[4]:m[5]])})
		}
	}
	if len(hits) == 0 {
		return
	}
	// sort by start
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].start < hits[j-1].start; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	parent := t.Parent()
	pos := t.Segment.Start
	cur := ast.Node(t)
	insert := func(n ast.Node) {
		parent.InsertAfter(parent, cur, n)
		cur = n
	}
	t.Segment = text.NewSegment(t.Segment.Start, t.Segment.Start+hits[0].start)
	t.SetSoftLineBreak(false)
	for i, h := range hits {
		l := ast.NewLink()
		l.Destination = []byte(h.href)
		l.AppendChild(l, ast.NewTextSegment(text.NewSegment(pos+h.start, pos+h.end)))
		insert(l)
		next := len(val)
		if i+1 < len(hits) {
			next = hits[i+1].start
		}
		if next > h.end {
			insert(ast.NewTextSegment(text.NewSegment(pos+h.end, pos+next)))
		}
	}
}

var policy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^[\w:.-]+$`)).OnElements("h1", "h2", "h3", "h4", "h5", "h6", "li", "sup")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^[\w -]+$`)).OnElements("a", "li", "sup", "div", "ol", "hr")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	p.AllowAttrs("align").Matching(regexp.MustCompile(`^(left|right|center)$`)).OnElements("td", "th")
	p.RequireNoFollowOnLinks(true)
	return p
}()

// Markdown renders src to sanitised HTML. Raw HTML in the source is dropped by
// goldmark and the output is passed through bluemonday as a second layer.
func Markdown(src []byte, c MarkdownContext) (string, error) {
	var buf bytes.Buffer
	m := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Footnote),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(rewriter{c}, 100)),
		),
	)
	if err := m.Convert(src, &buf); err != nil {
		return "", err
	}
	// Task-list checkboxes are read-only and need an accessible name (the sanitizer drops attributes, so add it afterwards).
	return strings.ReplaceAll(policy.Sanitize(buf.String()), `<input `, `<input aria-label="Task item" `), nil
}
