package output

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestJq(t *testing.T) {
	v := map[string]any{"repos": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}}, "n": 2.0}
	got, err := Jq(v, ".repos[].name")
	if err != nil || len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatal(got, err)
	}
	if got, _ := Jq(v, ".repos[1].name"); got[0] != "b" {
		t.Fatal(got)
	}
	if got, _ := Jq(v, ".repos[-1].name"); got[0] != "b" {
		t.Fatal(got)
	}
	if _, err := Jq(v, "length"); err == nil {
		t.Fatal("non-path expressions must be rejected")
	}
	if _, err := Jq(v, ".n.x"); err == nil {
		t.Fatal("reading a field of a number must fail")
	}
}

func TestPrintModes(t *testing.T) {
	var b bytes.Buffer
	v := map[string]any{"x": 1}
	if err := Print(&b, Options{}, v, func(w2 io.Writer) { _, _ = w2.Write([]byte("hi\n")) }); err != nil || b.String() != "hi\n" {
		t.Fatal(b.String(), err)
	}
	b.Reset()
	_ = Print(&b, Options{JSON: true}, v, nil)
	if !strings.Contains(b.String(), `"x": 1`) {
		t.Fatal(b.String())
	}
	b.Reset()
	_ = Print(&b, Options{JQ: ".x"}, v, nil)
	if b.String() != "1\n" {
		t.Fatal(b.String())
	}
}
