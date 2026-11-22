package cmd

import "github.com/spf13/cobra"

// issueCmd groups Issue commands.
var issueCmd = &cobra.Command{
	Use:   "issue",
	Short: "Create, search and manage Issues",
}

func init() { rootCmd.AddCommand(issueCmd) }
