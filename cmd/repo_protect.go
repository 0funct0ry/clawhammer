package cmd

import "github.com/spf13/cobra"

// repoProtectCmd groups protection rule commands.
var repoProtectCmd = &cobra.Command{
	Use:   "protect",
	Short: "Manage branch and tag protection rules",
}

func init() { repoCmd.AddCommand(repoProtectCmd) }
