package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// branchCreateCmd creates a branch.
var branchCreateCmd = &cobra.Command{
	Use:   "create <owner>/<repo> <branch>",
	Short: "Create a branch from a ref (default: the default branch)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		from, _ := f.GetString("from")
		return client.BranchCreate(cmd.Context(), host, args[0], args[1], from, cmd.OutOrStdout())
	},
}

func init() {
	branchCmd.AddCommand(branchCreateCmd)
	f := branchCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "from", "Branch, tag or commit the new branch starts from")
}
