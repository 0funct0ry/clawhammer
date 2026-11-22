package cmd

import "github.com/spf13/cobra"

// adminCmd groups site administration commands.
var adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Administer this clawhammer instance",
}

func init() { rootCmd.AddCommand(adminCmd) }
