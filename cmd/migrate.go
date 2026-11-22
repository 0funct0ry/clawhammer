package cmd

import "github.com/spf13/cobra"

// migrateCmd groups the database migration commands.
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Inspect and apply database migrations",
}

func init() { rootCmd.AddCommand(migrateCmd) }
