package convert

import (
	"encoding/json"
	"regexp"
	"strings"
)

var plainYAML = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_./-]*$`)

var yamlReserved = map[string]bool{"true": true, "false": true, "null": true, "yes": true, "no": true, "on": true, "off": true, "y": true, "n": true, "~": true}

func yq(s string) string {
	if plainYAML.MatchString(s) && !yamlReserved[strings.ToLower(s)] {
		return s
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

func yscalar(v value) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case number:
		if isFloat(x) && !strings.ContainsAny(string(x), "eE") && !strings.Contains(string(x), ".") {
			return string(x) + ".0"
		}
		return string(x)
	case string:
		return yq(x)
	}
	return ""
}

// YAML renders the model as canonical YAML (two-space indent, model key order).
func YAML(root *omap) string {
	var b strings.Builder
	writeYMap(&b, root, 0)
	return b.String()
}

func indent(n int) string { return strings.Repeat("  ", n) }

func writeYMap(b *strings.Builder, m *omap, depth int) {
	for _, k := range m.keys {
		writeYEntry(b, indent(depth)+yq(k)+":", m.vals[k], depth)
	}
}

// literalOK reports whether s can be written as a `|` block.
func literalOK(s string) bool {
	if !strings.Contains(s, "\n") || s == "" {
		return false
	}
	for _, r := range s {
		if (r < 0x20 && r != '\n') || r == 0x7f {
			return false
		}
	}
	first := strings.SplitN(s, "\n", 2)[0]
	return !strings.HasPrefix(first, " ") && !strings.HasPrefix(first, "\t") && strings.TrimLeft(s, "\n") == s && !strings.HasSuffix(strings.TrimRight(s, "\n"), " ")
}

func writeYEntry(b *strings.Builder, head string, v value, depth int) {
	switch x := v.(type) {
	case *omap:
		if len(x.keys) == 0 {
			b.WriteString(head + " {}\n")
			return
		}
		b.WriteString(head + "\n")
		writeYMap(b, x, depth+1)
	case []value:
		if len(x) == 0 {
			b.WriteString(head + " []\n")
			return
		}
		allScalar := true
		for _, e := range x {
			allScalar = allScalar && isScalar(e)
			if s, ok := e.(string); ok && strings.Contains(s, "\n") {
				allScalar = false
			}
		}
		if allScalar {
			parts := make([]string, len(x))
			for i, e := range x {
				parts[i] = yscalar(e)
			}
			line := head + " [" + strings.Join(parts, ", ") + "]"
			if len(line) <= 100 {
				b.WriteString(line + "\n")
				return
			}
		}
		b.WriteString(head + "\n")
		for _, e := range x {
			writeYItem(b, e, depth+1)
		}
	case string:
		if literalOK(x) {
			chomp := ""
			trimmed := strings.TrimRight(x, "\n")
			switch n := len(x) - len(trimmed); {
			case n == 0:
				chomp = "-"
			case n > 1:
				chomp = "+"
			}
			b.WriteString(head + " |" + chomp + "\n")
			body := trimmed
			if chomp == "+" {
				body = x[:len(x)-1]
			}
			for _, l := range strings.Split(body, "\n") {
				if l == "" {
					b.WriteString("\n")
				} else {
					b.WriteString(indent(depth+1) + l + "\n")
				}
			}
			return
		}
		b.WriteString(head + " " + yscalar(x) + "\n")
	default:
		b.WriteString(head + " " + yscalar(v) + "\n")
	}
}

func writeYItem(b *strings.Builder, v value, depth int) {
	pre := indent(depth) + "- "
	switch x := v.(type) {
	case *omap:
		if len(x.keys) == 0 {
			b.WriteString(pre + "{}\n")
			return
		}
		var sub strings.Builder
		writeYMap(&sub, x, 0)
		lines := strings.Split(strings.TrimSuffix(sub.String(), "\n"), "\n")
		for i, l := range lines {
			if i == 0 {
				b.WriteString(pre + l + "\n")
			} else {
				b.WriteString(indent(depth) + "  " + l + "\n")
			}
		}
	case []value:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = yscalar(e)
		}
		b.WriteString(pre + "[" + strings.Join(parts, ", ") + "]\n")
	default:
		b.WriteString(pre + yscalar(v) + "\n")
	}
}
