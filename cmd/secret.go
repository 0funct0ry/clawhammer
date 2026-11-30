package cmd

import "github.com/spf13/cobra"

// secretCmd groups Secret commands (write-only: values are never shown).
var secretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Manage Pipeline Secrets (write-only)",
}

func init() { rootCmd.AddCommand(secretCmd) }
