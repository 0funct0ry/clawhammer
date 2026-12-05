package cmd

import "github.com/spf13/cobra"

// agentTokenCmd groups Agent token commands.
var agentTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Manage Agent tokens (cwh_agt_)",
}

func init() { agentCmd.AddCommand(agentTokenCmd) }
