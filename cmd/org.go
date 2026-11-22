package cmd

import "github.com/spf13/cobra"

// orgCmd groups Organization commands.
var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "Manage Organizations, members and Teams",
}

func init() { rootCmd.AddCommand(orgCmd) }
