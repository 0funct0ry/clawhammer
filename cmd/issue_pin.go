package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issuePinCmd pins or unpins an Issue (at most three per Repository).
var issuePinCmd = &cobra.Command{
	Use:   "pin <number>",
	Short: "Pin or unpin an Issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		n, err := issueNumberArg(args[0])
		if err != nil {
			return err
		}
		unpin, _ := f.GetBool("unpin")
		return client.IssuePin(cmd.Context(), host, repo, n, unpin, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	issueCmd.AddCommand(issuePinCmd)
	f := issuePinCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.Bool(f, "unpin", "Unpin instead of pinning")
}
