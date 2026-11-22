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

// issueCommentCmd adds a comment to an Issue.
var issueCommentCmd = &cobra.Command{
	Use:   "comment <number>",
	Short: "Comment on an Issue",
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
		body, _ := f.GetString("body")
		return client.IssueComment(cmd.Context(), host, repo, n, body, cmd.OutOrStdout(), oo)
	},
}

func init() {
	issueCmd.AddCommand(issueCommentCmd)
	f := issueCommentCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "body", "Comment text (Markdown)")
}
