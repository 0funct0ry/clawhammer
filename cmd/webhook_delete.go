package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookDeleteCmd removes a Webhook.
var webhookDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a Webhook and its delivery log",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, _ := hookScope(cmd.Flags())
		return client.HookDelete(cmd.Context(), host, sc, args[0], cmd.OutOrStdout())
	},
}

func init() {
	webhookCmd.AddCommand(webhookDeleteCmd)
	hookScopeFlags(webhookDeleteCmd.Flags())
}
