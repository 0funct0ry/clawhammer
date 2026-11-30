package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookListCmd lists Webhooks.
var webhookListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Webhooks of a Repository (--repo) or an Organization (--org)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		return client.HookList(cmd.Context(), host, sc, cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookListCmd)
	hookScopeFlags(webhookListCmd.Flags())
	hookOutFlags(webhookListCmd.Flags())
}
