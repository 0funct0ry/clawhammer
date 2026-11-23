package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// prListCmd lists Pull Requests.
var prListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Pull Requests (open by default)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		var o client.PullListOptions
		o.State, _ = f.GetString("state")
		o.Search, _ = f.GetString("search")
		o.Author, _ = f.GetString("author")
		o.Base, _ = f.GetString("base")
		o.Cursor, _ = f.GetString("cursor")
		o.Labels, _ = f.GetStringSlice("label")
		o.Limit, _ = f.GetInt("limit")
		return client.PullList(cmd.Context(), host, repo, o, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prListCmd)
	f := prListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "state", "Filter by state: open, closed, merged or all")
	flagreg.String(f, "search", "Search query")
	flagreg.String(f, "author", "Author")
	flagreg.String(f, "base", "Base branch")
	flagreg.String(f, "cursor", "Pagination cursor")
	flagreg.StringSlice(f, "label", "Label (repeatable)")
	flagreg.Int(f, "limit", 30, "Maximum number of results")
}
