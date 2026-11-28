package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoArchiveCmd Archive a Repository (read-only everywhere)
var repoArchiveCmd = &cobra.Command{
	Use:   "archive",
	Short: "Archive a Repository (read-only everywhere)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		return client.RepoArchive(cmd.Context(), host, slug, true, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoArchiveCmd)
	f := repoArchiveCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")

}
