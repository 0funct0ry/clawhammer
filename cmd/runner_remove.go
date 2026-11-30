package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// runnerRemoveCmd: Remove a Runner.
var runnerRemoveCmd = &cobra.Command{
	Use:   "remove <id>",
	Short: "Remove a Runner (its token stops working and its Jobs are requeued)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.RunnerRemove(cmd.Context(), host, args[0], cmd.OutOrStdout())
	},
}

func init() {
	runnerCmd.AddCommand(runnerRemoveCmd)
	flagreg.String(runnerRemoveCmd.Flags(), "host", "clawhammer server to talk to")
}
