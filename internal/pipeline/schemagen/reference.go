package schemagen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func typeText(m map[string]any) string {
	if r, ok := m["$ref"].(string); ok {
		return "[" + strings.TrimPrefix(r, "#/$defs/") + "](#" + strings.ToLower(strings.TrimPrefix(r, "#/$defs/")) + ")"
	}
	t := ""
	switch x := m["type"].(type) {
	case string:
		t = x
	case []any:
		var p []string
		for _, v := range x {
			p = append(p, fmt.Sprint(v))
		}
		t = strings.Join(p, " \\| ")
	}
	switch t {
	case "array":
		if it, ok := m["items"].(map[string]any); ok {
			return "list of " + typeText(it)
		}
	case "object":
		if ap, ok := m["additionalProperties"].(map[string]any); ok {
			return "map of " + typeText(ap)
		}
	}
	if e, ok := m["enum"].([]any); ok {
		var p []string
		for _, v := range e {
			p = append(p, fmt.Sprintf("`%v`", v))
		}
		return strings.Join(p, " \\| ")
	}
	if t == "" {
		t = "table"
	}
	return t
}

// Reference renders the syntax reference (Markdown tables, one per model type) from the generated schema,
// so it can never drift from the model's doc comments.
func Reference(modelDir string) (string, error) {
	raw, err := Generate(modelDir)
	if err != nil {
		return "", err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return "", err
	}
	defs, _ := root["$defs"].(map[string]any)
	names := make([]string, 0, len(defs))
	for n := range defs {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		// Pipeline first, then alphabetical
		return names[i] < names[j]
	})
	var b strings.Builder
	table := func(title string, m map[string]any) {
		fmt.Fprintf(&b, "## %s\n\n", title)
		if d, ok := m["description"].(string); ok {
			fmt.Fprintf(&b, "%s\n\n", d)
		}
		props, _ := m["properties"].(map[string]any)
		req := map[string]bool{}
		if r, ok := m["required"].([]any); ok {
			for _, v := range r {
				req[fmt.Sprint(v)] = true
			}
		}
		keys := make([]string, 0, len(props))
		for k := range props {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("| Key | Type | Required | Description |\n|---|---|---|---|\n")
		for _, k := range keys {
			p := props[k].(map[string]any)
			desc, _ := p["description"].(string)
			r := ""
			if req[k] {
				r = "yes"
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", k, typeText(p), r, strings.ReplaceAll(desc, "|", "\\|"))
		}
		b.WriteString("\n")
	}
	b.WriteString("---\ntitle: \"Syntax reference\"\n---\n\n<!-- generated from the Go model by internal/pipeline/schemagen; do not edit -->\n\nEvery key of a Pipeline file. The file is YAML or TOML (the same keys in both); unknown keys are errors. Values of type `Duration` look like `90s`, `20m`, `1h30m` or `7d`; `Size` values look like `512MiB`. Strings marked Expr may contain `${ expression }` (see [Expressions](/pipelines/expressions/)).\n\n")
	top := root
	if _, ok := root["$ref"]; ok {
		top = defs["Pipeline"].(map[string]any)
	}
	table("Pipeline (top level)", top)
	for _, n := range names {
		if n == "Pipeline" {
			continue
		}
		table(n, defs[n].(map[string]any))
	}
	return b.String(), nil
}
