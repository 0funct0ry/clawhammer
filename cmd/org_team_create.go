package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// orgTeamCreateCmd creates a Team in an Organization.
var orgTeamCreateCmd = &cobra.Command{
	Use:   "create <org> <team>",
	Short: "Create a Team",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		name, _ := f.GetString("name")
		role, _ := f.GetString("role")
		return client.TeamCreate(cmd.Context(), host, args[0], args[1], name, role, cmd.OutOrStdout())
	},
}

func init() {
	orgTeamCmd.AddCommand(orgTeamCreateCmd)
	f := orgTeamCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "name", "Display name")
	flagreg.String(f, "role", "Default role for Repository grants: read, write or admin")
}
