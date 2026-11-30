package output

import (
	"bytes"
	"errors"
	"io"
	"reflect"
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

func TestJqSubset(t *testing.T) {
	v := map[string]any{
		"items": []any{
			map[string]any{"name": "a", "n": 1.0, "ok": true, "tags": []any{"x"}},
			map[string]any{"name": "b", "n": 5.0, "ok": false, "tags": []any{}},
			map[string]any{"name": "c", "n": 9.0, "ok": true, "tags": []any{"y", "z"}},
		},
		"my-key": "v",
	}
	cases := map[string][]any{
		".items | length":                                    {3.0},
		".items[] | select(.n > 2) | .name":                  {"b", "c"},
		`.items[] | select(.name == "a" or .n >= 9) | .name`: {"a", "c"},
		".items[] | select(.ok and .n < 9) | .name":          {"a"},
		`.items[] | select(.name != "b") | .name`:            {"a", "c"},
		".items | map(.n)":                                   {[]any{1.0, 5.0, 9.0}},
		".items[0] | keys":                                   {[]any{"n", "name", "ok", "tags"}},
		".items[] | .tags | length":                          {1.0, 0.0, 2.0},
		".items | map(select(.ok) | .name)":                  {[]any{"a", "c"}},
		`.["my-key"]`:                                        nil, // bracket-string keys are not in the subset
		".my-key":                                            {"v"},
		".missing":                                           {nil},
		".items[10]":                                         {nil},
		`"lit"`:                                              {"lit"},
		"3":                                                  {3.0},
		"true":                                               {true},
		"(.items | length) == 3":                             {true},
	}
	for expr, want := range cases {
		got, err := Jq(v, expr)
		if want == nil {
			var ue *UsageError
			if !errors.As(err, &ue) {
				t.Errorf("%s: want usage error, got %v %v", expr, got, err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v (%v) want %v", expr, got, err, want)
		}
	}
	for _, bad := range []string{".a +", "sort", ".items[] | select(", "$x", ".a ? b", "reduce .[] as $x (0; .)", `.items | map(`, "|"} {
		_, err := Jq(v, bad)
		var ue *UsageError
		if !errors.As(err, &ue) {
			t.Errorf("%q must be a usage error, got %v", bad, err)
		}
	}
}

func TestPrintBadJQIsUsageError(t *testing.T) {
	var b bytes.Buffer
	err := Print(&b, Options{JQ: ".a | sort"}, map[string]any{"a": 1}, nil)
	var ue *UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("want *UsageError, got %v", err)
	}
}
