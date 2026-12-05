package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentTokenCreateCmd issues an Agent token, shown once.
var agentTokenCreateCmd = &cobra.Command{
	Use:   "create <slug>",
	Short: "Create an Agent token (shown once)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		name, _ := f.GetString("name")
		ttl, _ := f.GetDuration("ttl")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentTokenCreate(cmd.Context(), host, args[0], name, ttl, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentTokenCmd.AddCommand(agentTokenCreateCmd)
	f := agentTokenCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "name", "Token name")
	flagreg.Duration(f, "ttl", 0, "Token lifetime, for example 720h (0 = no expiry)")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = agentTokenCreateCmd.MarkFlagRequired("name")
}
