// Package convert renders a validated Pipeline model as canonical YAML or TOML.
// Comments and anchors are not preserved; the round-trip guarantee is on the model.
package convert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// value is an ordered generic value: ordered map, []value, string, bool, number text or nil.
type value interface{}

type omap struct {
	keys []string
	vals map[string]value
}

type number string

// toTree encodes the model as JSON (ordered) and decodes it again into ordered values.
func toTree(p *model.Pipeline) (*omap, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := decode(dec)
	if err != nil {
		return nil, err
	}
	return v.(*omap), nil
}

func decode(dec *json.Decoder) (value, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := t.(type) {
	case json.Delim:
		switch x {
		case '{':
			m := &omap{vals: map[string]value{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k := kt.(string)
				v, err := decode(dec)
				if err != nil {
					return nil, err
				}
				m.keys = append(m.keys, k)
				m.vals[k] = v
			}
			if _, err := dec.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return m, nil
		case '[':
			l := []value{}
			for dec.More() {
				v, err := decode(dec)
				if err != nil {
					return nil, err
				}
				l = append(l, v)
			}
			if _, err := dec.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return l, nil
		}
	case json.Number:
		return number(x), nil
	case string, bool, nil:
		return x, nil
	}
	return nil, fmt.Errorf("unexpected JSON token %v", t)
}

func isFloat(n number) bool { return strings.ContainsAny(string(n), ".eE") }

func isScalar(v value) bool {
	switch v.(type) {
	case *omap, []value:
		return false
	}
	return true
}
