package failures

import (
	"bytes"
	"encoding/xml"
	"strings"
)

type juSuite struct {
	Suites []juSuite `xml:"testsuite"`
	Cases  []juCase  `xml:"testcase"`
}

type juCase struct {
	Name      string   `xml:"name,attr"`
	Classname string   `xml:"classname,attr"`
	File      string   `xml:"file,attr"`
	Line      int      `xml:"line,attr"`
	Failures  []juFail `xml:"failure"`
	Errors    []juFail `xml:"error"`
	Out       string   `xml:"system-out"`
	Err       string   `xml:"system-err"`
}

type juFail struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

func parseJUnit(data []byte) ([]Finding, error) {
	if err := checkXML(data); err != nil {
		return nil, err
	}
	var root juSuite
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	var out []Finding
	var walk func(s juSuite)
	walk = func(s juSuite) {
		for _, c := range s.Cases {
			fails := append(append([]juFail{}, c.Failures...), c.Errors...)
			if len(fails) == 0 {
				continue
			}
			f := fails[0]
			id := c.Name
			if c.Classname != "" {
				id = c.Classname + "." + c.Name
			}
			msg := strings.TrimSpace(f.Message)
			if msg == "" {
				msg = firstLine(f.Body)
			}
			if msg == "" {
				msg = "test failed"
			}
			path, line := c.File, c.Line
			if path == "" {
				p, l, _ := firstPos(f.Body)
				path, line = p, l
			}
			ex := strings.TrimSpace(c.Out + "\n" + c.Err)
			if ex == "" {
				ex = strings.TrimSpace(f.Body)
			}
			out = append(out, Finding{Tool: "junit", Severity: SevError, Kind: KindTest, Test: id, Path: path, Line: line,
				Rule: f.Type, Message: msg, Excerpt: ex, StepIndex: -1})
		}
		for _, n := range s.Suites {
			walk(n)
		}
	}
	walk(root)
	return out, nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
