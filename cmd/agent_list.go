package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentListCmd lists Agents.
var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Agents of an Organization, or yours and those you sponsor",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		org, _ := f.GetString("org")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentList(cmd.Context(), host, org, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentCmd.AddCommand(agentListCmd)
	f := agentListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "org", "Organization whose Agents to list")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
