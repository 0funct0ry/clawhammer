package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentPolicyExplainCmd answers "what can this Agent do?".
var agentPolicyExplainCmd = &cobra.Command{
	Use:   "explain",
	Short: "Explain whether an Agent may do an action on a branch and paths, and which rule decides",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		agent, _ := f.GetString("agent")
		action, _ := f.GetString("action")
		ref, _ := f.GetString("ref")
		paths, _ := f.GetString("paths")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentPolicyExplain(cmd.Context(), host, repo, agent, action, ref, paths, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentPolicyCmd.AddCommand(agentPolicyExplainCmd)
	f := agentPolicyExplainCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "agent", "Agent")
	flagreg.String(f, "action", "Action to explain")
	flagreg.String(f, "ref", "Git ref")
	flagreg.String(f, "paths", "Comma-separated paths")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = agentPolicyExplainCmd.MarkFlagRequired("repo")
	_ = agentPolicyExplainCmd.MarkFlagRequired("agent")
	_ = agentPolicyExplainCmd.MarkFlagRequired("action")
}
