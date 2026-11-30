package cmd

import "github.com/spf13/cobra"

// notificationCmd groups notification commands.
var notificationCmd = &cobra.Command{
	Use:   "notification",
	Short: "List and triage your notifications",
}

func init() { rootCmd.AddCommand(notificationCmd) }
