package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoForkCmd forks a Repository into your account or an Organization.
var repoForkCmd = &cobra.Command{
	Use:   "fork",
	Short: "Fork a Repository into your account or an Organization",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		to, _ := f.GetString("to")
		name, _ := f.GetString("name")
		return client.RepoFork(cmd.Context(), host, slug, to, name, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoForkCmd)
	f := repoForkCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository to fork, owner/name")
	flagreg.String(f, "to", "Owner of the fork (your account by default)")
	flagreg.String(f, "name", "Name of the fork (the parent's name by default)")
}
