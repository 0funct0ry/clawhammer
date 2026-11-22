package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issueListCmd lists and searches Issues.
var issueListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Issues (open by default)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		oo := output.Options{JSON: asJSON, JQ: jq}
		var o client.IssueListOptions
		o.State, _ = f.GetString("state")
		o.Search, _ = f.GetString("search")
		o.Assignee, _ = f.GetString("assignee")
		o.Author, _ = f.GetString("author")
		o.Milestone, _ = f.GetString("milestone")
		o.Cursor, _ = f.GetString("cursor")
		o.Labels, _ = f.GetStringSlice("label")
		o.Limit, _ = f.GetInt("limit")
		return client.IssueList(cmd.Context(), host, repo, o, cmd.OutOrStdout(), oo)
	},
}

func init() {
	issueCmd.AddCommand(issueListCmd)
	f := issueListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "state", "Filter by state: open, closed or all")
	flagreg.String(f, "search", "Search query")
	flagreg.String(f, "assignee", "Assignee")
	flagreg.String(f, "author", "Author")
	flagreg.String(f, "milestone", "Milestone")
	flagreg.String(f, "cursor", "Pagination cursor")
	flagreg.StringSlice(f, "label", "Label (repeatable)")
	flagreg.Int(f, "limit", 30, "Maximum number of results")
}
