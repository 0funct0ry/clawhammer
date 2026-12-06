package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// leaseClaimCmd claim a lease on an issue (42 or #42), a branch, or a path glob.
var leaseClaimCmd = &cobra.Command{
	Use:   "claim <issue|branch|path> <target>",
	Short: "Claim a Lease on an Issue (42 or #42), a branch, or a path glob",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		purpose, _ := f.GetString("purpose")
		ttl, _ := f.GetDuration("ttl")
		return client.LeaseClaim(cmd.Context(), host, repo, args[0], args[1], purpose, ttl, cmd.OutOrStdout(), o)
	},
}

func init() {
	leaseCmd.AddCommand(leaseClaimCmd)
	f := leaseClaimCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = leaseClaimCmd.MarkFlagRequired("repo")
	flagreg.String(f, "purpose", "Lease purpose")
	flagreg.Duration(f, "ttl", 0, "Lease duration, for example 30m (0 = the server default)")
}
