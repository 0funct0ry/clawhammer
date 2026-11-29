package plan

import (
	"fmt"
	"strconv"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// InputError is a manual-input problem with a stable code.
type InputError struct{ Code, Name, Msg string }

func (e InputError) Error() string { return e.Msg }

// CoerceInputs validates raw manual inputs against the declaration and returns
// typed values (defaults filled in). Undeclared inputs are errors.
func CoerceInputs(p *model.Pipeline, raw map[string]string) (map[string]any, []InputError) {
	out := map[string]any{}
	var errs []InputError
	var decl model.OrderedMap[model.Input]
	if p.On != nil && p.On.Manual != nil {
		decl = p.On.Manual.Inputs
	}
	for name := range raw {
		if _, ok := decl.Get(name); !ok {
			errs = append(errs, InputError{"input.unknown", name, fmt.Sprintf("Unknown input %q.", name)})
		}
	}
	for _, e := range decl {
		in := e.Value
		s, given := raw[e.Key]
		if !given {
			switch {
			case in.Default != nil:
				out[e.Key] = normalizeDefault(in.Default)
			case in.Required:
				errs = append(errs, InputError{"input.required", e.Key, fmt.Sprintf("Input %q is required.", e.Key)})
			default:
				out[e.Key] = nil
			}
			continue
		}
		switch in.Type {
		case "string":
			out[e.Key] = s
		case "bool":
			b, err := strconv.ParseBool(s)
			if err != nil || (s != "true" && s != "false") {
				errs = append(errs, InputError{"input.invalid", e.Key, fmt.Sprintf("Input %q must be true or false.", e.Key)})
				continue
			}
			out[e.Key] = b
		case "number":
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				errs = append(errs, InputError{"input.invalid", e.Key, fmt.Sprintf("Input %q must be a number.", e.Key)})
				continue
			}
			out[e.Key] = f
		case "choice":
			ok := false
			for _, o := range in.Options {
				ok = ok || o == s
			}
			if !ok {
				errs = append(errs, InputError{"input.invalid", e.Key, fmt.Sprintf("Input %q must be one of %v.", e.Key, in.Options)})
				continue
			}
			out[e.Key] = s
		}
	}
	return out, errs
}

func normalizeDefault(v any) any {
	switch x := v.(type) {
	case int64:
		return float64(x)
	}
	return v
}
