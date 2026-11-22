package cmd

import "github.com/spf13/cobra"

// authCmd groups credential commands.
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Log in to a clawhammer server",
}

func init() { rootCmd.AddCommand(authCmd) }
