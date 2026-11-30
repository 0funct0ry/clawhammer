package failures

import "sort"

// WriteSARIF converts entries (with their Job context) to a SARIF 2.1.0 document, one run per tool.
func WriteSARIF(b *RunBundle) map[string]any {
	type item struct {
		e   Entry
		job string
	}
	byTool := map[string][]item{}
	for _, j := range b.Jobs {
		for _, e := range j.Failures {
			byTool[e.Tool] = append(byTool[e.Tool], item{e, j.Key})
		}
	}
	tools := make([]string, 0, len(byTool))
	for t := range byTool {
		tools = append(tools, t)
	}
	sort.Strings(tools)
	runs := make([]any, 0, len(tools))
	for _, tool := range tools {
		rules := []any{}
		seen := map[string]bool{}
		results := []any{}
		for _, it := range byTool[tool] {
			e := it.e
			id := e.Rule
			if id == "" {
				id = tool
			}
			if !seen[id] {
				seen[id] = true
				rules = append(rules, map[string]any{"id": id})
			}
			lvl := e.Severity
			if lvl != "error" && lvl != "warning" {
				lvl = "note"
			}
			r := map[string]any{
				"ruleId": id, "level": lvl, "message": map[string]any{"text": e.Message},
				"partialFingerprints": map[string]any{"clawhammer/v1": e.Fingerprint},
				"properties":          map[string]any{"job": it.job, "run": b.Run.Number, "firstSeenRun": e.FirstSeenRun, "test": e.Test},
			}
			if e.Path != "" {
				region := map[string]any{}
				if e.Line > 0 {
					region["startLine"] = e.Line
					if e.Col > 0 {
						region["startColumn"] = e.Col
					}
					if e.EndLine >= e.Line {
						region["endLine"] = e.EndLine
					}
				}
				pl := map[string]any{"artifactLocation": map[string]any{"uri": e.Path, "uriBaseId": "%SRCROOT%"}}
				if len(region) > 0 {
					pl["region"] = region
				}
				r["locations"] = []any{map[string]any{"physicalLocation": pl}}
			}
			results = append(results, r)
		}
		runs = append(runs, map[string]any{"tool": map[string]any{"driver": map[string]any{"name": tool, "rules": rules}}, "results": results})
	}
	return map[string]any{"$schema": "https://json.schemastore.org/sarif-2.1.0.json", "version": "2.1.0", "runs": runs}
}
