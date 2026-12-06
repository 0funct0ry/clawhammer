package cmd

import "github.com/spf13/cobra"

// planCmd groups the Plan commands. They exist only when agent features are enabled on the server.
var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "Propose, view and decide Plans on Issues",
}

func init() { rootCmd.AddCommand(planCmd) }
