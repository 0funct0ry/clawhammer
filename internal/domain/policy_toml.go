package domain

import (
	"encoding/json"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// PolicyFromText converts a policy document written as TOML or JSON to canonical JSON and validates it.
// Text starting with "{" is JSON; anything else is TOML (the keys mirror the JSON document, SPEC §14.3).
func PolicyFromText(text string) ([]byte, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return []byte("{}"), nil
	}
	raw := []byte(t)
	if !strings.HasPrefix(t, "{") {
		var m map[string]any
		if err := toml.Unmarshal(raw, &m); err != nil {
			return nil, Err(ErrInvalid, "policy.invalid", "policy is not valid TOML: "+err.Error())
		}
		var err error
		if raw, err = json.Marshal(m); err != nil {
			return nil, err
		}
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, Err(ErrInvalid, "policy.invalid", "policy is not valid JSON: "+err.Error())
	}
	out, _ := json.Marshal(m)
	if err := ValidateDocument(out); err != nil {
		return nil, err
	}
	return out, nil
}

// PolicyToTOML renders a policy document (JSON) as TOML.
func PolicyToTOML(doc []byte) (string, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return "", err
	}
	b, err := toml.Marshal(m)
	return string(b), err
}
