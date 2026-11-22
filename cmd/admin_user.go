package cmd

import "github.com/spf13/cobra"

// adminUserCmd groups User administration commands.
var adminUserCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage Users",
}

func init() { adminCmd.AddCommand(adminUserCmd) }
