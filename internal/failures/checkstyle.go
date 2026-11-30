package failures

import (
	"bytes"
	"encoding/xml"
)

type csDoc struct {
	Files []struct {
		Name   string `xml:"name,attr"`
		Errors []struct {
			Line     int    `xml:"line,attr"`
			Column   int    `xml:"column,attr"`
			Severity string `xml:"severity,attr"`
			Message  string `xml:"message,attr"`
			Source   string `xml:"source,attr"`
		} `xml:"error"`
	} `xml:"file"`
}

func parseCheckstyle(data []byte) ([]Finding, error) {
	if err := checkXML(data); err != nil {
		return nil, err
	}
	var d csDoc
	if err := xml.NewDecoder(bytes.NewReader(data)).Decode(&d); err != nil {
		return nil, err
	}
	var out []Finding
	for _, f := range d.Files {
		for _, e := range f.Errors {
			sev := SevNote
			switch e.Severity {
			case "error":
				sev = SevError
			case "warning":
				sev = SevWarning
			}
			out = append(out, Finding{Tool: "checkstyle", Severity: sev, Kind: KindLint, Path: f.Name, Line: e.Line, Col: e.Column,
				Rule: e.Source, Message: e.Message, StepIndex: -1})
		}
	}
	return out, nil
}
