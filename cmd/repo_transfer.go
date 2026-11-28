package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoTransferCmd Ask to transfer a Repository to another owner (the target must accept)
var repoTransferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "Ask to transfer a Repository to another owner (the target must accept)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		to, _ := f.GetString("to")
		name, _ := f.GetString("name")
		force, _ := f.GetBool("force")
		return client.RepoTransfer(cmd.Context(), host, slug, to, name, force, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoTransferCmd)
	f := repoTransferCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "to", "Destination owner")
	flagreg.String(f, "name", "New name at the destination")
	flagreg.Bool(f, "force", "Site administrators: move immediately without acceptance")
}
