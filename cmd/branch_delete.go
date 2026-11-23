package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// branchDeleteCmd deletes a branch; it stays restorable for 30 days.
var branchDeleteCmd = &cobra.Command{
	Use:   "delete <owner>/<repo> <branch>",
	Short: "Delete a branch (restorable for 30 days; protection rules apply)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.BranchDelete(cmd.Context(), host, args[0], args[1], cmd.OutOrStdout())
	},
}

func init() {
	branchCmd.AddCommand(branchDeleteCmd)
	flagreg.String(branchDeleteCmd.Flags(), "host", "clawhammer server to talk to")
}
