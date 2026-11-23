package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// branchRestoreCmd restores a deleted branch.
var branchRestoreCmd = &cobra.Command{
	Use:   "restore <owner>/<repo> <branch>",
	Short: "Restore a branch deleted in the last 30 days",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.BranchRestore(cmd.Context(), host, args[0], args[1], cmd.OutOrStdout())
	},
}

func init() {
	branchCmd.AddCommand(branchRestoreCmd)
	flagreg.String(branchRestoreCmd.Flags(), "host", "clawhammer server to talk to")
}
