package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoDeleteCmd Delete a Repository (restorable by a site administrator for 7 days)
var repoDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a Repository (restorable by a site administrator for 7 days)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		if yes, _ := f.GetBool("yes"); !yes {
			return fmt.Errorf("deleting %s needs --yes", slug)
		}
		return client.RepoDelete(cmd.Context(), host, slug, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoDeleteCmd)
	f := repoDeleteCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
}
