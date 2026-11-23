package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// prCheckoutCmd checks out a Pull Request's head branch in the current repository.
var prCheckoutCmd = &cobra.Command{
	Use:   "checkout <number>",
	Short: "Fetch and check out the head branch of a Pull Request",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		branch, _ := f.GetString("branch")
		n, err := prNumber(args[0])
		if err != nil {
			return err
		}
		return client.PullCheckout(cmd.Context(), host, repo, n, ".", branch, cmd.OutOrStdout())
	},
}

func init() {
	prCmd.AddCommand(prCheckoutCmd)
	f := prCheckoutCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "branch", "Local branch name (default: the head branch name)")
}
