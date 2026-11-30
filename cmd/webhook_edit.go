package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// webhookEditCmd changes a Webhook.
var webhookEditCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Change a Webhook; --enable re-enables one that was disabled after repeated failures",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, sc, o := hookScope(cmd.Flags())
		in, err := hookInput(cmd)
		if err != nil {
			return err
		}
		en, _ := cmd.Flags().GetBool("enable")
		dis, _ := cmd.Flags().GetBool("disable")
		if en && dis {
			return errors.New("use either --enable or --disable")
		}
		if en || dis {
			v := en
			in.Active = &v
		}
		return client.HookEdit(cmd.Context(), host, sc, args[0], in, cmd.OutOrStdout(), o)
	},
}

func init() {
	webhookCmd.AddCommand(webhookEditCmd)
	hookScopeFlags(webhookEditCmd.Flags())
	hookEditFlags(webhookEditCmd.Flags())
	flagreg.Bool(webhookEditCmd.Flags(), "enable", "Enable the Webhook (clears an automatic disable)")
	flagreg.Bool(webhookEditCmd.Flags(), "disable", "Disable the Webhook")
	hookOutFlags(webhookEditCmd.Flags())
}
