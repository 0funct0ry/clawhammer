// Package prompts holds the embedded, golden-tested text of the MCP prompts (M19, D11).
// Prompts never include Secrets; callers pass already-capped data.
package prompts

import (
	"bytes"
	"embed"
	"text/template"
)

//go:embed *.tmpl
var files embed.FS

var tpl = template.Must(template.ParseFS(files, "*.tmpl"))

// Data is everything a template may use.
type Data struct {
	Owner, Repo string
	Run         int
	Number      int
	Failures    string // capped run_failures JSON
	PR          string // capped pr_get JSON
	AgentsMD    string // only when Agents are enabled and the file exists
	AgentsOn    bool
}

// Render executes the named template ("fix-failing-run", "review-pr").
func Render(name string, d Data) (string, error) {
	var b bytes.Buffer
	if err := tpl.ExecuteTemplate(&b, name+".tmpl", d); err != nil {
		return "", err
	}
	return b.String(), nil
}
