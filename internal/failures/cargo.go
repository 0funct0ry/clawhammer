package failures

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var rsPos = regexp.MustCompile(`([\w./\\-]+\.rs):(\d+):(\d+)`)

func parseCargo(data []byte) ([]Finding, error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), MaxLine)
	var out []Finding
	events := 0
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var e struct {
			Type    string `json:"type"`
			Event   string `json:"event"`
			Name    string `json:"name"`
			Stdout  string `json:"stdout"`
			Reason  string `json:"reason"`
			Message struct {
				Level string `json:"level"`
				Text  string `json:"message"`
				Code  *struct {
					Code string `json:"code"`
				} `json:"code"`
				Spans []struct {
					File      string `json:"file_name"`
					LineStart int    `json:"line_start"`
					ColStart  int    `json:"column_start"`
					LineEnd   int    `json:"line_end"`
					Primary   bool   `json:"is_primary"`
				} `json:"spans"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &e) != nil {
			continue
		}
		switch {
		case e.Type == "test" && e.Event == "failed":
			events++
			f := Finding{Tool: "cargo-test", Severity: SevError, Kind: KindTest, Test: e.Name, Excerpt: clean(e.Stdout), StepIndex: -1,
				Message: "test " + e.Name + " failed"}
			if m := rsPos.FindStringSubmatch(e.Stdout); m != nil {
				f.Path = m[1]
				f.Line, _ = strconv.Atoi(m[2])
				f.Col, _ = strconv.Atoi(m[3])
			}
			for _, l := range strings.Split(e.Stdout, "\n") {
				if strings.Contains(l, "panicked at") {
					continue
				}
				if t := strings.TrimSpace(l); t != "" && f.Message == "test "+e.Name+" failed" && strings.Contains(e.Stdout, "panicked at") {
					f.Message = t
				}
			}
			out = append(out, f)
		case e.Reason == "compiler-message":
			events++
			lv := e.Message.Level
			if lv != "error" && lv != "warning" {
				continue
			}
			sev := SevError
			if lv == "warning" {
				sev = SevWarning
			}
			f := Finding{Tool: "rustc", Severity: sev, Kind: KindBuild, Message: e.Message.Text, StepIndex: -1}
			if e.Message.Code != nil {
				f.Rule = e.Message.Code.Code
			}
			for _, s := range e.Message.Spans {
				if s.Primary {
					f.Path, f.Line, f.Col, f.EndLine = s.File, s.LineStart, s.ColStart, s.LineEnd
					break
				}
			}
			out = append(out, f)
		case e.Type != "" || e.Reason != "":
			events++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if events == 0 {
		return nil, errors.New("no cargo/libtest JSON events found")
	}
	return out, nil
}
