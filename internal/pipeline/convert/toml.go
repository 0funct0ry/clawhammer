package convert

import (
	"encoding/json"
	"regexp"
	"strings"
)

var bareTOML = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func tkey(k string) string {
	if bareTOML.MatchString(k) {
		return k
	}
	return tstr(k)
}

func tstr(s string) string {
	if strings.ContainsAny(s, `"\`) && !strings.Contains(s, "'") && !strings.ContainsAny(s, "\n\r\t") && !hasControl(s) {
		return "'" + s + "'"
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	out := strings.TrimSuffix(b.String(), "\n")
	return strings.ReplaceAll(out, `\u007f`, `\u007f`)
}

func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func tscalar(v value) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "true"
		}
		return "false"
	case number:
		if isFloat(x) && !strings.Contains(string(x), ".") && !strings.ContainsAny(string(x), "eE") {
			return string(x) + ".0"
		}
		return string(x)
	case string:
		return tstr(x)
	}
	return "\"\""
}

func tinline(v value) string {
	switch x := v.(type) {
	case []value:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = tinline(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *omap:
		parts := make([]string, len(x.keys))
		for i, k := range x.keys {
			parts[i] = tkey(k) + " = " + tinline(x.vals[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return tscalar(v)
}

func isTableArray(v value) bool {
	l, ok := v.([]value)
	if !ok || len(l) == 0 {
		return false
	}
	for _, e := range l {
		if _, ok := e.(*omap); !ok {
			return false
		}
	}
	return true
}

// TOML renders the model as canonical TOML: values first, then tables, then arrays of tables.
func TOML(root *omap) string {
	var b strings.Builder
	writeTable(&b, root, nil, false)
	return strings.TrimLeft(b.String(), "\n")
}

func writeTable(b *strings.Builder, m *omap, path []string, header bool) {
	direct, children := false, false
	for _, k := range m.keys {
		if _, isMap := m.vals[k].(*omap); isMap || isTableArray(m.vals[k]) {
			children = true
		} else {
			direct = true
		}
	}
	if header && (direct || !children) {
		b.WriteString("\n[" + strings.Join(path, ".") + "]\n")
	}
	writeArrayItem(b, m, path)
}

// writeArrayItem writes the body of one `[[path]]` element (no header).
func writeArrayItem(b *strings.Builder, m *omap, path []string) {
	for _, k := range m.keys {
		v := m.vals[k]
		if _, isMap := v.(*omap); isMap || isTableArray(v) {
			continue
		}
		b.WriteString(tkey(k) + " = " + tinline(v) + "\n")
	}
	for _, k := range m.keys {
		if sub, ok := m.vals[k].(*omap); ok {
			writeTable(b, sub, append(append([]string{}, path...), tkey(k)), true)
		}
	}
	for _, k := range m.keys {
		if isTableArray(m.vals[k]) {
			p := append(append([]string{}, path...), tkey(k))
			for _, e := range m.vals[k].([]value) {
				b.WriteString("\n[[" + strings.Join(p, ".") + "]]\n")
				writeArrayItem(b, e.(*omap), p)
			}
		}
	}
}
