package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issueEditCmd changes an Issue's title, body, labels, assignees or Milestone.
var issueEditCmd = &cobra.Command{
	Use:   "edit <number>",
	Short: "Edit an Issue (--label and --assignee replace the whole set)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		oo := output.Options{JSON: asJSON, JQ: jq}
		n, err := strconv.Atoi(strings.TrimPrefix(args[0], "#"))
		if err != nil || n < 1 {
			return fmt.Errorf("issue number must be a positive integer, got %q", args[0])
		}
		var o client.IssueEditOptions
		str := func(name string) *string {
			if !f.Changed(name) {
				return nil
			}
			v, _ := f.GetString(name)
			return &v
		}
		list := func(name string) *[]string {
			if !f.Changed(name) {
				return nil
			}
			v, _ := f.GetStringSlice(name)
			return &v
		}
		o.Title, o.Body, o.Milestone = str("title"), str("body"), str("milestone")
		o.Labels, o.Assignees = list("label"), list("assignee")
		return client.IssueEdit(cmd.Context(), host, repo, n, o, cmd.OutOrStdout(), oo)
	},
}

func init() {
	issueCmd.AddCommand(issueEditCmd)
	f := issueEditCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "title", "Title")
	flagreg.String(f, "body", "Body (Markdown)")
	flagreg.String(f, "milestone", "Milestone (empty string clears it)")
	flagreg.StringSlice(f, "label", "Label (repeatable; replaces the set)")
	flagreg.StringSlice(f, "assignee", "Assignee (repeatable; replaces the set)")
}
