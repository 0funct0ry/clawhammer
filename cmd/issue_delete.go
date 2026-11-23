package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// issueDeleteCmd permanently deletes an Issue.
var issueDeleteCmd = &cobra.Command{
	Use:   "delete <number>",
	Short: "Permanently delete an Issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		n, err := issueNumberArg(args[0])
		if err != nil {
			return err
		}
		if yes, _ := f.GetBool("yes"); !yes {
			return fmt.Errorf("deleting #%d cannot be undone; pass --yes to confirm", n)
		}
		return client.IssueDelete(cmd.Context(), host, repo, n, cmd.OutOrStdout())
	},
}

func init() {
	issueCmd.AddCommand(issueDeleteCmd)
	f := issueDeleteCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
}
