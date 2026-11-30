package failures

import (
	"bytes"
	"encoding/json"
	"errors"
)

func parseESLint(data []byte) ([]Finding, error) {
	var d []struct {
		FilePath string `json:"filePath"`
		Messages []struct {
			RuleID   *string `json:"ruleId"`
			Severity int     `json:"severity"`
			Message  string  `json:"message"`
			Line     int     `json:"line"`
			Column   int     `json:"column"`
			EndLine  int     `json:"endLine"`
			Fatal    bool    `json:"fatal"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&d); err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errors.New("expected a JSON array")
	}
	var out []Finding
	for _, f := range d {
		for _, m := range f.Messages {
			sev := SevWarning
			if m.Severity == 2 || m.Fatal {
				sev = SevError
			}
			rule := ""
			if m.RuleID != nil {
				rule = *m.RuleID
			}
			out = append(out, Finding{Tool: "eslint", Severity: sev, Kind: KindLint, Path: f.FilePath, Line: m.Line, Col: m.Column,
				EndLine: m.EndLine, Rule: rule, Message: m.Message, StepIndex: -1})
		}
	}
	return out, nil
}
