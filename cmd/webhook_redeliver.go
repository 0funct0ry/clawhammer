package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookRedeliverCmd re-sends one delivery.
var webhookRedeliverCmd = &cobra.Command{
	Use:   "redeliver <webhook-id> <delivery-id>",
	Short: "Re-send a delivery once with a fresh signature (no automatic retries)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		return client.HookRedeliver(cmd.Context(), host, sc, args[0], args[1], cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookRedeliverCmd)
	hookScopeFlags(webhookRedeliverCmd.Flags())
	hookOutFlags(webhookRedeliverCmd.Flags())
}
