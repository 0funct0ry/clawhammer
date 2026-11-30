package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookViewCmd shows one Webhook.
var webhookViewCmd = &cobra.Command{
	Use:   "view <id>",
	Short: "Show a Webhook (the secret is never shown)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		return client.HookView(cmd.Context(), host, sc, args[0], cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookViewCmd)
	hookScopeFlags(webhookViewCmd.Flags())
	hookOutFlags(webhookViewCmd.Flags())
}
