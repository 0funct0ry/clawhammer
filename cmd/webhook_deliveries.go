package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// webhookDeliveriesCmd lists a Webhook's recent deliveries.
var webhookDeliveriesCmd = &cobra.Command{
	Use:   "deliveries <id>",
	Short: "List the recent deliveries of a Webhook",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		limit, _ := cmd.Flags().GetInt("limit")
		return client.HookDeliveries(cmd.Context(), host, sc, args[0], limit, cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookDeliveriesCmd)
	hookScopeFlags(webhookDeliveriesCmd.Flags())
	flagreg.Int(webhookDeliveriesCmd.Flags(), "limit", 30, "Maximum results")
	hookOutFlags(webhookDeliveriesCmd.Flags())
}
