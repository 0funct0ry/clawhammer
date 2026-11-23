package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// branchRenameCmd renames a branch.
var branchRenameCmd = &cobra.Command{
	Use:   "rename <owner>/<repo> <branch>",
	Short: "Rename a branch; open Pull Requests follow it",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		to, _ := f.GetString("to")
		return client.BranchRename(cmd.Context(), host, args[0], args[1], to, cmd.OutOrStdout())
	},
}

func init() {
	branchCmd.AddCommand(branchRenameCmd)
	f := branchRenameCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "to", "The new branch name")
	_ = branchRenameCmd.MarkFlagRequired("to")
}
