package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issueCreateCmd opens an Issue.
var issueCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Open an Issue",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		oo := output.Options{JSON: asJSON, JQ: jq}
		var o client.IssueCreateOptions
		o.Title, _ = f.GetString("title")
		o.Body, _ = f.GetString("body")
		o.Template, _ = f.GetString("template")
		o.Milestone, _ = f.GetString("milestone")
		o.Labels, _ = f.GetStringSlice("label")
		o.Assignees, _ = f.GetStringSlice("assignee")
		o.Web, _ = f.GetBool("web")
		return client.IssueCreate(cmd.Context(), host, repo, o, cmd.OutOrStdout(), oo)
	},
}

func init() {
	issueCmd.AddCommand(issueCreateCmd)
	f := issueCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "title", "Title")
	flagreg.String(f, "body", "Body (Markdown)")
	flagreg.String(f, "template", "Issue template name")
	flagreg.String(f, "milestone", "Milestone")
	flagreg.StringSlice(f, "label", "Label (repeatable)")
	flagreg.StringSlice(f, "assignee", "Assignee (repeatable)")
	flagreg.Bool(f, "web", "Print the browser URL of the new-Issue form instead of creating")
}
