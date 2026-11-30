package failures

import (
	"bytes"
	"encoding/json"
	"strings"
)

type sarifDoc struct {
	Version string `json:"version"`
	Runs    []struct {
		Tool struct {
			Driver struct {
				Name string `json:"name"`
			} `json:"driver"`
		} `json:"tool"`
		Results []struct {
			RuleID  string `json:"ruleId"`
			Level   string `json:"level"`
			Message struct {
				Text string `json:"text"`
			} `json:"message"`
			Suppressions []json.RawMessage `json:"suppressions"`
			Locations    []struct {
				Physical struct {
					Artifact struct {
						URI string `json:"uri"`
					} `json:"artifactLocation"`
					Region struct {
						StartLine   int `json:"startLine"`
						StartColumn int `json:"startColumn"`
						EndLine     int `json:"endLine"`
					} `json:"region"`
				} `json:"physicalLocation"`
			} `json:"locations"`
		} `json:"results"`
	} `json:"runs"`
}

func parseSARIF(data []byte) ([]Finding, string, error) {
	var d sarifDoc
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&d); err != nil {
		return nil, "", err
	}
	notice := ""
	if d.Version != "2.1.0" {
		notice = "report.version: SARIF version " + d.Version + " is not 2.1.0; parsing attempted"
	}
	var out []Finding
	for _, r := range d.Runs {
		tool := r.Tool.Driver.Name
		if tool == "" {
			tool = "sarif"
		}
		for _, res := range r.Results {
			if len(res.Suppressions) > 0 {
				continue
			}
			sev := SevWarning
			switch strings.ToLower(res.Level) {
			case "error":
				sev = SevError
			case "note", "none":
				sev = SevNote
			}
			f := Finding{Tool: tool, Severity: sev, Kind: KindLint, Rule: res.RuleID, Message: res.Message.Text, StepIndex: -1}
			if len(res.Locations) > 0 {
				p := res.Locations[0].Physical
				f.Path, f.Line, f.Col, f.EndLine = p.Artifact.URI, p.Region.StartLine, p.Region.StartColumn, p.Region.EndLine
			}
			out = append(out, f)
		}
	}
	return out, notice, nil
}
