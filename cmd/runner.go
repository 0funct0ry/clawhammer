package cmd

import "github.com/spf13/cobra"

// runnerCmd groups standalone Runner commands.
var runnerCmd = &cobra.Command{
	Use:   "runner",
	Short: "Register, start, list and remove standalone Runners",
}

func init() { rootCmd.AddCommand(runnerCmd) }
