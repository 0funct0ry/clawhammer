package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoUnstarCmd removes a star from a Repository.
var repoUnstarCmd = &cobra.Command{
	Use:   "unstar <owner>/<repo>",
	Short: "Remove your star from a Repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.RepoStar(cmd.Context(), host, args[0], false, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoUnstarCmd)
	flagreg.String(repoUnstarCmd.Flags(), "host", "clawhammer server to talk to")
}
