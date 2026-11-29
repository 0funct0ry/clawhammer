// Package plan turns a validated Pipeline and an event into a Job plan:
// trigger matching, matrix expansion, `needs` fan-in and `when` evaluation. It
// executes nothing.
package plan

import (
	"fmt"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// Matrix limits.
const (
	MaxRawCombos = 1024
	MaxCombos    = 64
)

// MatrixError carries a validation code.
type MatrixError struct{ Code, Msg string }

func (e *MatrixError) Error() string { return e.Msg }

// Combo is one matrix combination, in axis order (includes may add keys).
type Combo = model.OrderedMap[any]

// Expansion is the result of expanding a matrix.
type Expansion struct {
	Combos []Combo
	// UnmatchedExcludes lists indexes of exclude entries that removed nothing.
	UnmatchedExcludes []int
}

func sameScalar(a, b any) bool {
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	}
	fa, oka := num(a)
	fb, okb := num(b)
	return oka && okb && fa == fb
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// Expand expands a matrix: cartesian product of axes in declaration order,
// then exclude entries, then include entries (ELABORATION §8.3). A nil matrix
// yields one empty combination.
func Expand(m *model.Matrix) (*Expansion, error) {
	if m == nil || (len(m.Axes) == 0 && len(m.Include) == 0) {
		return &Expansion{Combos: []Combo{nil}}, nil
	}
	raw := 1
	for _, a := range m.Axes {
		if len(a.Value) == 0 {
			return nil, &MatrixError{"matrix.empty_axis", fmt.Sprintf("Matrix axis %q has no values.", a.Key)}
		}
		raw *= len(a.Value)
		if raw > MaxRawCombos {
			return nil, &MatrixError{"matrix.too_large", fmt.Sprintf("The matrix has more than %d raw combinations.", MaxRawCombos)}
		}
	}
	var combos []Combo
	if len(m.Axes) > 0 {
		combos = []Combo{nil}
		for _, a := range m.Axes {
			var next []Combo
			for _, c := range combos {
				for _, v := range a.Value {
					nc := append(append(Combo{}, c...), model.Entry[any]{Key: a.Key, Value: v})
					next = append(next, nc)
				}
			}
			combos = next
		}
	}
	res := &Expansion{}
	for i, ex := range m.Exclude {
		kept := combos[:0:0]
		removed := false
		for _, c := range combos {
			if matches(c, ex) {
				removed = true
				continue
			}
			kept = append(kept, c)
		}
		if !removed {
			res.UnmatchedExcludes = append(res.UnmatchedExcludes, i)
		}
		combos = kept
	}
	axisNames := map[string]bool{}
	for _, a := range m.Axes {
		axisNames[a.Key] = true
	}
	for _, inc := range m.Include {
		var keys Combo
		for _, e := range inc {
			if axisNames[e.Key] {
				keys = append(keys, e)
			}
		}
		matched := false
		if len(keys) > 0 {
			for i, c := range combos {
				if matches(c, keys) {
					matched = true
					for _, e := range inc {
						if !axisNames[e.Key] {
							combos[i] = set(c, e)
							c = combos[i]
						}
					}
				}
			}
		}
		if !matched {
			combos = append(combos, append(Combo{}, inc...))
		}
	}
	if len(combos) > MaxCombos {
		return nil, &MatrixError{"matrix.too_large", fmt.Sprintf("The matrix expands to %d combinations (maximum %d).", len(combos), MaxCombos)}
	}
	res.Combos = combos
	return res, nil
}

func matches(c Combo, entry Combo) bool {
	for _, e := range entry {
		v, ok := c.Get(e.Key)
		if !ok || !sameScalar(v, e.Value) {
			return false
		}
	}
	return true
}

func set(c Combo, e model.Entry[any]) Combo {
	out := append(Combo{}, c...)
	for i := range out {
		if out[i].Key == e.Key {
			out[i].Value = e.Value
			return out
		}
	}
	return append(out, e)
}
