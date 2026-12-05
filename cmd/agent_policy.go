package cmd

import "github.com/spf13/cobra"

// agentPolicyCmd groups the Autonomy Policy commands.
var agentPolicyCmd = &cobra.Command{
	Use:   "policy",
	Short: "Show, change and explain Autonomy Policies",
}

func init() { agentCmd.AddCommand(agentPolicyCmd) }
