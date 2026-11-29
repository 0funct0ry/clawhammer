package plan

import (
	"encoding/json"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

func ax(k string, v ...any) model.Entry[[]any] { return model.Entry[[]any]{Key: k, Value: v} }
func en(kv ...any) Combo {
	var c Combo
	for i := 0; i < len(kv); i += 2 {
		c = append(c, model.Entry[any]{Key: kv[i].(string), Value: kv[i+1]})
	}
	return c
}
func js(e *Expansion) string { b, _ := json.Marshal(e.Combos); return string(b) }

func TestExpand(t *testing.T) {
	m := &model.Matrix{Axes: model.OrderedMap[[]any]{ax("os", "linux", "mac"), ax("go", "1.22", "1.23")}}
	e, err := Expand(m)
	if err != nil || js(e) != `[{"os":"linux","go":"1.22"},{"os":"linux","go":"1.23"},{"os":"mac","go":"1.22"},{"os":"mac","go":"1.23"}]` {
		t.Fatal(js(e), err)
	}
	m.Exclude = []Combo{en("os", "mac", "go", "1.22"), en("os", "win")}
	e, _ = Expand(m)
	if len(e.Combos) != 3 || len(e.UnmatchedExcludes) != 1 || e.UnmatchedExcludes[0] != 1 {
		t.Fatal(js(e), e.UnmatchedExcludes)
	}
	m.Exclude = nil
	m.Include = []Combo{en("os", "linux", "extra", "x"), en("os", "win", "go", "1.23")}
	e, _ = Expand(m)
	// extra merges into both linux combos; win is appended as a new combination
	if len(e.Combos) != 5 || js(e)[:60] == "" {
		t.Fatal(js(e))
	}
	if v, _ := e.Combos[0].Get("extra"); v != "x" {
		t.Fatal(js(e))
	}
	if v, _ := e.Combos[1].Get("extra"); v != "x" {
		t.Fatal(js(e))
	}
	if v, _ := e.Combos[2].Get("extra"); v != nil {
		t.Fatal(js(e))
	}
	if v, _ := e.Combos[4].Get("os"); v != "win" {
		t.Fatal(js(e))
	}
}

func TestExpandOnlyInclude(t *testing.T) {
	e, err := Expand(&model.Matrix{Include: []Combo{en("a", int64(1)), en("a", int64(2))}})
	if err != nil || len(e.Combos) != 2 {
		t.Fatal(js(e), err)
	}
}

func TestExpandNilAndNumbers(t *testing.T) {
	e, _ := Expand(nil)
	if len(e.Combos) != 1 {
		t.Fatal()
	}
	m := &model.Matrix{Axes: model.OrderedMap[[]any]{ax("n", int64(1), float64(2))}, Exclude: []Combo{en("n", float64(1))}}
	e, _ = Expand(m)
	if len(e.Combos) != 1 {
		t.Fatalf("1 and 1.0 are the same number: %s", js(e))
	}
}

func TestExpandLimits(t *testing.T) {
	vals := func(n int) []any {
		o := make([]any, n)
		for i := range o {
			o[i] = int64(i)
		}
		return o
	}
	cases := map[string]*model.Matrix{
		"matrix.empty_axis": {Axes: model.OrderedMap[[]any]{ax("a")}},
		"matrix.too_large":  {Axes: model.OrderedMap[[]any]{{Key: "a", Value: vals(65)}}},
	}
	cases["matrix.too_large"].Axes = append(cases["matrix.too_large"].Axes, model.Entry[[]any]{Key: "b", Value: vals(20)})
	for code, m := range cases {
		_, err := Expand(m)
		me, ok := err.(*MatrixError)
		if !ok || me.Code != code {
			t.Errorf("%s: %v", code, err)
		}
	}
	// 65 combos after expansion, raw product within 1024
	_, err := Expand(&model.Matrix{Axes: model.OrderedMap[[]any]{{Key: "a", Value: vals(65)}}})
	if me, ok := err.(*MatrixError); !ok || me.Code != "matrix.too_large" {
		t.Fatal(err)
	}
}
