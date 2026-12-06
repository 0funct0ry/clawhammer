package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// leaseRenewCmd extend your lease from now.
var leaseRenewCmd = &cobra.Command{
	Use:   "renew <id>",
	Short: "Extend your Lease from now",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		ttl, _ := f.GetDuration("ttl")
		return client.LeaseRenew(cmd.Context(), host, repo, args[0], ttl, cmd.OutOrStdout(), o)
	},
}

func init() {
	leaseCmd.AddCommand(leaseRenewCmd)
	f := leaseRenewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = leaseRenewCmd.MarkFlagRequired("repo")
	flagreg.Duration(f, "ttl", 0, "Lease duration, for example 30m (0 = the server default)")
}
