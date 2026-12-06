package cmd

import "github.com/spf13/cobra"

// adminRepoCmd groups Repository maintenance commands.
var adminRepoCmd = &cobra.Command{
	Use:   "repo",
	Short: "Maintain Repositories on disk",
}

func init() { adminCmd.AddCommand(adminRepoCmd) }
