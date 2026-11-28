package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoUnarchiveCmd Unarchive a Repository
var repoUnarchiveCmd = &cobra.Command{
	Use:   "unarchive",
	Short: "Unarchive a Repository",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		return client.RepoArchive(cmd.Context(), host, slug, false, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoUnarchiveCmd)
	f := repoUnarchiveCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")

}
