package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoStarCmd stars a Repository.
var repoStarCmd = &cobra.Command{
	Use:   "star <owner>/<repo>",
	Short: "Star a Repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.RepoStar(cmd.Context(), host, args[0], true, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoStarCmd)
	flagreg.String(repoStarCmd.Flags(), "host", "clawhammer server to talk to")
}
