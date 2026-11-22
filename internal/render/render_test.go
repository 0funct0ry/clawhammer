package render

import (
	"strings"
	"testing"
)

var ctx = MarkdownContext{Owner: "ann", Repo: "api", Ref: "main", Dir: "docs"}

func TestMarkdownXSS(t *testing.T) {
	cases := map[string]string{
		"script":     "<script>alert(1)</script>",
		"onerror":    `<img src=x onerror=alert(1)>`,
		"js link":    "[x](javascript:alert(1))",
		"iframe":     `<iframe src="https://evil"></iframe>`,
		"svg":        `<svg onload=alert(1)></svg>`,
		"style":      `<style>body{display:none}</style>`,
		"data link":  "[x](data:text/html;base64,PHNjcmlwdD4=)",
		"mixed case": `<ScRiPt>alert(1)</ScRiPt>`,
		"form":       `<form action="https://evil"><input></form>`,
	}
	bad := []string{"<script", "onerror", "javascript:", "<iframe", "onload", "<style", "data:text", "<form"}
	for name, in := range cases {
		out, err := Markdown([]byte(in), ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range bad {
			if strings.Contains(strings.ToLower(out), b) {
				t.Errorf("%s: output contains %q: %s", name, b, out)
			}
		}
	}
}

func TestMarkdownLinks(t *testing.T) {
	out, _ := Markdown([]byte("[a](../README.md) [b](sub/) ![i](img/x.png) [e](https://example.com) [h](#top)"), ctx)
	for _, want := range []string{
		`href="/ann/api/blob/main/README.md"`,
		`href="/ann/api/tree/main/docs/sub"`,
		`src="/ann/api/raw/main/docs/img/x.png"`,
		`href="https://example.com"`,
		`href="#top"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	esc, _ := Markdown([]byte("[x](../../../etc/passwd)"), ctx)
	if strings.Contains(esc, "/blob/main/") && strings.Contains(esc, "etc/passwd") {
		t.Errorf("escaped repo root: %s", esc)
	}
}

func TestMarkdownAutolinks(t *testing.T) {
	sha := strings.Repeat("a", 40)
	out, _ := Markdown([]byte("thanks @bob, see "+sha+" and #12 `@code`"), ctx)
	if !strings.Contains(out, `href="/bob"`) || !strings.Contains(out, "/ann/api/commit/"+sha) || !strings.Contains(out, `href="/ann/api/issues/12"`) {
		t.Errorf("autolinks missing: %s", out)
	}
	if strings.Contains(out, `href="/code"`) || strings.Contains(out, "issues/0") {
		t.Errorf("unexpected autolink: %s", out)
	}
}

func TestMarkdownGFM(t *testing.T) {
	out, _ := Markdown([]byte("# Title\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n- [x] done\n"), ctx)
	for _, want := range []string{`<h1 id="title">`, "<table>", `type="checkbox"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestHighlight(t *testing.T) {
	h := Highlight("a.go", "package a\n\nfunc A() {}\n")
	if h.Lang != "Go" || len(h.Lines) != 3 || !strings.Contains(h.Lines[0], `class="`) {
		t.Fatalf("%+v", h)
	}
	plain := Highlight("notes.unknownext", "<b>hi</b>\n")
	if plain.Lines[0] != "&lt;b&gt;hi&lt;/b&gt;" {
		t.Fatalf("not escaped: %q", plain.Lines[0])
	}
	big := Highlight("a.go", strings.Repeat("x\n", MaxHighlightLines+1))
	if !big.Raw {
		t.Fatal("large file should be raw")
	}
	if css := CSS("github", "github-dark"); !strings.Contains(css, `[data-theme="dark"]`) {
		t.Fatal("css lacks dark scope")
	}
}
