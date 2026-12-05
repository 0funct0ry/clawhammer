package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// agentCreateCmd creates an Agent with a mandatory Sponsor.
var agentCreateCmd = &cobra.Command{
	Use:   "create <slug>",
	Short: "Create an Agent sponsored by a User",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		var o client.AgentCreateOpts
		o.Org, _ = f.GetString("org")
		o.Sponsor, _ = f.GetString("sponsor")
		o.Client, _ = f.GetString("client")
		o.Provider, _ = f.GetString("provider")
		o.Model, _ = f.GetString("model")
		o.Description, _ = f.GetString("description")
		o.Capabilities, _ = f.GetStringSlice("capabilities")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.AgentCreate(cmd.Context(), host, args[0], o, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	agentCmd.AddCommand(agentCreateCmd)
	f := agentCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "org", "Organization that owns the Agent (default: your account)")
	flagreg.String(f, "sponsor", "Sponsor, a User (default: you)")
	flagreg.String(f, "client", "Agent client, for example claude-code, codex, cursor or custom")
	flagreg.String(f, "provider", "Model provider, for example anthropic")
	flagreg.String(f, "model", "Model name")
	flagreg.String(f, "description", "Description")
	flagreg.StringSlice(f, "capabilities", "Declared capabilities (default: all except merge)")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
