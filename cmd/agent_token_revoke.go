package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// agentTokenRevokeCmd revokes an Agent token.
var agentTokenRevokeCmd = &cobra.Command{
	Use:   "revoke <slug> <token-id>",
	Short: "Revoke an Agent token",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.AgentTokenRevoke(cmd.Context(), host, args[0], args[1], cmd.OutOrStdout())
	},
}

func init() {
	agentTokenCmd.AddCommand(agentTokenRevokeCmd)
	flagreg.String(agentTokenRevokeCmd.Flags(), "host", "clawhammer server to talk to")
}
