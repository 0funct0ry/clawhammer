package model

import (
	"bytes"
	"encoding/json"
)

// Entry is one key/value pair of an OrderedMap.
type Entry[V any] struct {
	Key   string
	Value V
}

// OrderedMap is a string-keyed map that preserves source order. It encodes
// to a JSON object with keys in that order, so model equality in tests is the
// canonical JSON encoding.
type OrderedMap[V any] []Entry[V]

// Get returns the value for key.
func (m OrderedMap[V]) Get(key string) (V, bool) {
	for _, e := range m {
		if e.Key == key {
			return e.Value, true
		}
	}
	var zero V
	return zero, false
}

// Keys returns the keys in source order.
func (m OrderedMap[V]) Keys() []string {
	out := make([]string, len(m))
	for i, e := range m {
		out[i] = e.Key
	}
	return out
}

// MarshalJSON encodes the map as an object, keeping order.
func (m OrderedMap[V]) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, e := range m {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(e.Key)
		v, err := json.Marshal(e.Value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// MarshalJSON encodes a Matrix in its source shape: axes as keys, then include and exclude.
func (m Matrix) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	first := true
	put := func(k string, v any) error {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		kk, _ := json.Marshal(k)
		b.Write(kk)
		b.WriteByte(':')
		b.Write(raw)
		return nil
	}
	for _, a := range m.Axes {
		if err := put(a.Key, a.Value); err != nil {
			return nil, err
		}
	}
	if len(m.Include) > 0 {
		if err := put("include", m.Include); err != nil {
			return nil, err
		}
	}
	if len(m.Exclude) > 0 {
		if err := put("exclude", m.Exclude); err != nil {
			return nil, err
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
