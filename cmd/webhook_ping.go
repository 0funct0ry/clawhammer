package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
)

// webhookPingCmd sends a test ping. It is `test` in SPEC; a file named webhook_test.go would be a Go test file, so the command is `ping` with `test` as an alias.
var webhookPingCmd = &cobra.Command{
	Use:     "ping <id>",
	Aliases: []string{"test"},
	Short:   "Send a test ping now and show the result (non-zero exit when it fails)",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		return client.HookTest(cmd.Context(), host, sc, args[0], cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookPingCmd)
	hookScopeFlags(webhookPingCmd.Flags())
	hookOutFlags(webhookPingCmd.Flags())
}
