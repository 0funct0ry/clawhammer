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

// issueLabelCmd adds labels to an Issue.
var issueLabelCmd = &cobra.Command{
	Use:   "label <number>",
	Short: "Add labels to an Issue",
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
		labels, _ := f.GetStringSlice("label")
		return client.IssueLabel(cmd.Context(), host, repo, n, labels, cmd.OutOrStdout(), oo)
	},
}

func init() {
	issueCmd.AddCommand(issueLabelCmd)
	f := issueLabelCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.StringSlice(f, "label", "Label to add (repeatable)")
}
