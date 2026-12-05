package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentPolicySetCmd replaces a policy from a file.
var agentPolicySetCmd = &cobra.Command{
	Use:   "set",
	Short: "Replace an Autonomy Policy from a TOML or JSON file (- reads standard input)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		org, _ := f.GetString("org")
		file, _ := f.GetString("file")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentPolicySet(cmd.Context(), host, repo, org, file, cmd.InOrStdin(), cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentPolicyCmd.AddCommand(agentPolicySetCmd)
	f := agentPolicySetCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "org", "Organization")
	flagreg.String(f, "file", "Read from a file")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = agentPolicySetCmd.MarkFlagRequired("file")
}
