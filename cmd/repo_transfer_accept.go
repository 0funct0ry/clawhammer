package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoTransferAcceptCmd Accept a pending Repository transfer
var repoTransferAcceptCmd = &cobra.Command{
	Use:   "accept",
	Short: "Accept a pending Repository transfer",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		return client.RepoTransferAnswer(cmd.Context(), host, slug, true, cmd.OutOrStdout())
	},
}

func init() {
	repoTransferCmd.AddCommand(repoTransferAcceptCmd)
	f := repoTransferAcceptCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")

}
