package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoRenameCmd Rename a Repository (the old name redirects for 90 days)
var repoRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "Rename a Repository (the old name redirects for 90 days)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		name, _ := f.GetString("name")
		return client.RepoRename(cmd.Context(), host, slug, name, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoRenameCmd)
	f := repoRenameCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "name", "New name")
}
