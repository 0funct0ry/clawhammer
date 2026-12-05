package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentPolicyGetCmd prints a stored policy document.
var agentPolicyGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Print an Autonomy Policy as TOML (a Repository's with --repo, an Organization's with --org, else yours)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		org, _ := f.GetString("org")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentPolicyGet(cmd.Context(), host, repo, org, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentPolicyCmd.AddCommand(agentPolicyGetCmd)
	f := agentPolicyGetCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "org", "Organization")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
