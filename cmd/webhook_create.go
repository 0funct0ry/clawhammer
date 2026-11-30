package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookCreateCmd creates a Webhook.
var webhookCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a Webhook (the secret comes from --secret-file or --secret-stdin, never from argv)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		in, err := hookInput(cmd)
		if err != nil {
			return err
		}
		if in.URL == nil {
			return errors.New("--url is required")
		}
		return client.HookCreate(cmd.Context(), host, sc, in, cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookCreateCmd)
	hookScopeFlags(webhookCreateCmd.Flags())
	hookEditFlags(webhookCreateCmd.Flags())
	hookOutFlags(webhookCreateCmd.Flags())
}
