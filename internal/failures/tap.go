package failures

import (
	"regexp"
	"strconv"
	"strings"
)

var tapRe = regexp.MustCompile(`^(not )?ok\b\s*(\d+)?\s*-?\s*(.*)$`)

func parseTAP(data []byte) ([]Finding, error) {
	ls, err := lines(data)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for i := 0; i < len(ls); i++ {
		l := ls[i]
		if strings.HasPrefix(l, "Bail out!") {
			out = append(out, Finding{Tool: "tap", Severity: SevError, Kind: KindTest, Test: "bail-out", Message: strings.TrimSpace(l), StepIndex: -1})
			continue
		}
		m := tapRe.FindStringSubmatch(l)
		if m == nil || m[1] == "" {
			continue
		}
		desc := m[3]
		up := strings.ToUpper(desc)
		if strings.Contains(up, "# TODO") || strings.Contains(up, "# SKIP") {
			continue
		}
		diag := map[string]string{}
		var block []string
		if i+1 < len(ls) && strings.TrimSpace(ls[i+1]) == "---" {
			j := i + 2
			for ; j < len(ls) && strings.TrimSpace(ls[j]) != "..."; j++ {
				block = append(block, ls[j])
				if k, v, ok := strings.Cut(strings.TrimSpace(ls[j]), ":"); ok {
					diag[k] = strings.Trim(strings.TrimSpace(v), `'"`)
				}
			}
			i = j
		}
		f := Finding{Tool: "tap", Severity: SevError, Kind: KindTest, Test: strings.TrimSpace(desc), Message: diag["message"],
			Path: diag["file"], Excerpt: strings.Join(block, "\n"), StepIndex: -1}
		f.Line, _ = strconv.Atoi(diag["line"])
		if f.Path == "" {
			f.Path, f.Line, f.Col = firstPos(diag["at"])
		}
		if f.Test == "" {
			f.Test = "test " + m[2]
		}
		if f.Message == "" {
			f.Message = "not ok: " + f.Test
		}
		out = append(out, f)
	}
	return out, nil
}
