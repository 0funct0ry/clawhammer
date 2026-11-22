package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// orgMemberAddCmd adds a User to an Organization or changes their role.
var orgMemberAddCmd = &cobra.Command{
	Use:   "add <org> <user>",
	Short: "Add a member (or change their role)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		role, _ := cmd.Flags().GetString("role")
		return client.OrgMemberSet(cmd.Context(), host, args[0], args[1], role, cmd.OutOrStdout())
	},
}

func init() {
	orgMemberCmd.AddCommand(orgMemberAddCmd)
	f := orgMemberAddCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "role", "Role: owner or member")
}
