package cmd

import "github.com/spf13/cobra"

// varCmd groups Variable commands.
var varCmd = &cobra.Command{
	Use:   "var",
	Short: "Manage Pipeline Variables",
}

func init() { rootCmd.AddCommand(varCmd) }
