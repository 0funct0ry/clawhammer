package cmd

import "github.com/spf13/cobra"

// repoCmd groups Repository commands.
var repoCmd = &cobra.Command{
	Use:   "repo",
	Short: "Create, list, view and clone Repositories",
}

func init() { rootCmd.AddCommand(repoCmd) }
