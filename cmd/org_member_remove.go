package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// orgMemberRemoveCmd removes a member from an Organization.
var orgMemberRemoveCmd = &cobra.Command{
	Use:   "remove <org> <user>",
	Short: "Remove a member",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.OrgMemberRemove(cmd.Context(), host, args[0], args[1], cmd.OutOrStdout())
	},
}

func init() {
	orgMemberCmd.AddCommand(orgMemberRemoveCmd)
	flagreg.String(orgMemberRemoveCmd.Flags(), "host", "clawhammer server to talk to")
}
