package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issueTransferCmd moves an Issue to another Repository.
var issueTransferCmd = &cobra.Command{
	Use:   "transfer <number> --to <owner/name>",
	Short: "Transfer an Issue to another Repository",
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
		to, _ := f.GetString("to")
		if to == "" {
			return fmt.Errorf("--to <owner/name> is required")
		}
		yes, _ := f.GetBool("yes")
		if !yes {
			return fmt.Errorf("transferring #%d to %s renumbers it and drops its Milestone; pass --yes to confirm", n, to)
		}
		return client.IssueTransfer(cmd.Context(), host, repo, n, to, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	issueCmd.AddCommand(issueTransferCmd)
	f := issueTransferCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "to", "Destination, or the new branch name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
}
