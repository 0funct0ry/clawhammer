package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Limits of the token-economy contract (D6).
const (
	DefaultLimit = 20
	MaxLimit     = 100
	TextCap      = 4096
)

// List is the shape of every list tool result. Offset is the index of the
// first item in the underlying collection; the wrapper uses it to mint a
// continuation cursor when it has to drop trailing items to fit the byte cap.
type List struct {
	Items      []any  `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	Total      *int   `json:"total,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
	Offset     int    `json:"-"`
	// CursorFn mints the continuation cursor after `kept` items when the byte cap
	// forces trailing items to be dropped (keyset cursors; nil: offset cursors).
	CursorFn func(kept int) string `json:"-"`
}

func (l *List) list() *List { return l }

// EncodeCursor / DecodeCursor make offset cursors opaque.
func EncodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("o:" + strconv.Itoa(offset)))
}

// DecodeCursor returns the offset in c ("" is 0); malformed is an invalid argument.
func DecodeCursor(c string) (int, error) {
	if c == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil || !strings.HasPrefix(string(b), "o:") {
		return 0, invalidArg("cursor is not valid; use next_cursor from a previous result")
	}
	n, err := strconv.Atoi(string(b[2:]))
	if err != nil || n < 0 {
		return 0, invalidArg("cursor is not valid; use next_cursor from a previous result")
	}
	return n, nil
}

// ClampLimit applies the default (20) and maximum (100).
func ClampLimit(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	return min(n, MaxLimit)
}

// CutText truncates s to TextCap bytes on a rune boundary.
func CutText(s string) (string, bool) {
	if len(s) <= TextCap {
		return s, false
	}
	cut := TextCap
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut], true
}

func compact(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// render turns a result into the single compact JSON text block: fields are
// applied, then the hard byte cap (the one place it is enforced).
func render(res any, fields []string, max int) (string, error) {
	b, err := compact(res)
	if err != nil {
		return "", err
	}
	if len(fields) > 0 {
		b, err = project(b, fields)
		if err != nil {
			return "", err
		}
	}
	if len(b) <= max {
		return string(b), nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return string(b[:max]), nil // not an object: hard cut
	}
	if items, ok := m["items"].([]any); ok && len(items) > 1 {
		offset := 0
		var cursorFn func(int) string
		if l, ok := res.(interface{ list() *List }); ok {
			offset, cursorFn = l.list().Offset, l.list().CursorFn
		}
		for len(items) > 1 {
			items = items[:len(items)-1]
			m["items"] = items
			m["truncated"] = true
			m["next_cursor"] = EncodeCursor(offset + len(items))
			if cursorFn != nil {
				m["next_cursor"] = cursorFn(len(items))
			}
			if nb, _ := compact(m); len(nb) <= max {
				return string(nb), nil
			}
		}
	}
	return shrinkLargest(m, max)
}

// shrinkLargest cuts the largest string field until the object fits.
func shrinkLargest(m map[string]any, max int) (string, error) {
	m["truncated"] = true
	for i := 0; i < 64; i++ {
		nb, _ := compact(m)
		if len(nb) <= max {
			return string(nb), nil
		}
		key, size := largestString(m)
		if key == "" {
			return "", fmt.Errorf("result cannot be reduced under %d bytes", max)
		}
		s := m[key].(string)
		over := len(nb) - max
		keep := max0(size - over - 16)
		m[key] = s[:cutAt(s, keep)]
	}
	nb, _ := compact(m)
	return string(nb), nil
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func cutAt(s string, n int) int {
	if n >= len(s) {
		return len(s)
	}
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return n
}

func largestString(m map[string]any) (string, int) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	best, size := "", 0
	for _, k := range keys {
		if s, ok := m[k].(string); ok && len(s) > size {
			best, size = k, len(s)
		}
	}
	return best, size
}

// project keeps only the named top-level fields of each item (or of the object).
func project(b []byte, fields []string) ([]byte, error) {
	keep := map[string]bool{}
	for _, f := range fields {
		keep[f] = true
	}
	filter := func(o map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range o {
			if keep[k] {
				out[k] = v
			}
		}
		return out
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return b, nil
	}
	if items, ok := m["items"].([]any); ok {
		for i, it := range items {
			if o, ok := it.(map[string]any); ok {
				items[i] = filter(o)
			}
		}
		return compact(m)
	}
	return compact(filter(m))
}

// CheckFields validates a `fields` selector against the view's JSON names.
func CheckFields(fields []string, view any) error {
	allowed := viewFields(view)
	ok := map[string]bool{}
	for _, a := range allowed {
		ok[a] = true
	}
	for _, f := range fields {
		if !ok[f] {
			return invalidArg(fmt.Sprintf("fields: unknown name %q; allowed: %s", f, strings.Join(allowed, ", ")))
		}
	}
	return nil
}
