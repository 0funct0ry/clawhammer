package failures

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

type goEvent struct {
	Action      string
	Package     string
	Test        string
	Output      string
	FailedBuild string
}

func parseGoTest(data []byte) ([]Finding, error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), MaxLine)
	type key struct{ pkg, test string }
	var order []key
	out := map[key]*strings.Builder{}
	failed := map[key]bool{}
	build := map[string]bool{}
	events := 0
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var e goEvent
		if json.Unmarshal(line, &e) != nil || e.Action == "" {
			continue
		}
		events++
		k := key{e.Package, e.Test}
		switch e.Action {
		case "output":
			b := out[k]
			if b == nil {
				b = &strings.Builder{}
				out[k] = b
			}
			if b.Len() < 64<<10 {
				b.WriteString(e.Output)
			}
		case "fail":
			if !failed[k] {
				failed[k] = true
				order = append(order, k)
			}
			if e.FailedBuild != "" {
				build[e.Package] = true
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if events == 0 {
		return nil, errors.New("no go test events found")
	}
	failingTests := map[string]bool{} // pkg -> has failing test
	for k := range failed {
		if k.test != "" {
			failingTests[k.pkg] = true
		}
	}
	var res []Finding
	for _, k := range order {
		text := ""
		if b := out[k]; b != nil {
			text = clean(b.String())
		}
		if k.test != "" {
			// fold parents whose failing children are reported
			parent := false
			for o := range failed {
				if o.pkg == k.pkg && strings.HasPrefix(o.test, k.test+"/") {
					parent = true
					break
				}
			}
			if parent {
				continue
			}
			p, l, c := firstPos(text)
			res = append(res, Finding{Tool: "go-test", Severity: SevError, Kind: KindTest, Test: k.test, Path: p, Line: l, Col: c,
				Message: testMessage(text, k.test), Excerpt: text, StepIndex: -1})
			continue
		}
		if failingTests[k.pkg] && !build[k.pkg] {
			continue
		}
		kind, msg := KindTest, "package "+k.pkg+" failed"
		if build[k.pkg] || strings.Contains(text, "[build failed]") {
			kind, msg = KindBuild, "package "+k.pkg+" failed to build"
		}
		p, l, c := firstPos(text)
		res = append(res, Finding{Tool: "go-test", Severity: SevError, Kind: kind, Test: "pkg:" + k.pkg, Path: p, Line: l, Col: c,
			Message: msg, Excerpt: text, StepIndex: -1})
	}
	return res, nil
}

// testMessage picks the first meaningful output line (after the --- FAIL header).
func testMessage(out, name string) string {
	for _, l := range strings.Split(out, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "=== ") || strings.HasPrefix(t, "--- ") {
			continue
		}
		if i := strings.Index(t, ": "); i > 0 && posRe.MatchString(t[:i+1]) {
			t = strings.TrimSpace(t[i+2:])
		}
		return t
	}
	return "test " + name + " failed"
}
