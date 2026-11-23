package cmd

import "github.com/spf13/cobra"

// branchCmd groups branch commands.
var branchCmd = &cobra.Command{
	Use:   "branch",
	Short: "Create, rename, delete and restore branches",
}

func init() { rootCmd.AddCommand(branchCmd) }
