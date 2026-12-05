package cmd

import "github.com/spf13/cobra"

// agentCmd groups Agent commands. They exist only when agent features are enabled on the server;
// otherwise each prints "agent features are disabled on this instance".
var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage Agents and their Sponsors",
}

func init() { rootCmd.AddCommand(agentCmd) }
