package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// orgTeamAddCmd adds an Organization member to a Team.
var orgTeamAddCmd = &cobra.Command{
	Use:   "add <org> <team> <user>",
	Short: "Add a member to a Team",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.TeamAddMember(cmd.Context(), host, args[0], args[1], args[2], cmd.OutOrStdout())
	},
}

func init() {
	orgTeamCmd.AddCommand(orgTeamAddCmd)
	flagreg.String(orgTeamAddCmd.Flags(), "host", "clawhammer server to talk to")
}
