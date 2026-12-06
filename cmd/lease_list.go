package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// leaseListCmd list the repository's leases.
var leaseListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the Repository's Leases",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		all, _ := f.GetBool("all")
		return client.LeaseList(cmd.Context(), host, repo, all, cmd.OutOrStdout(), o)
	},
}

func init() {
	leaseCmd.AddCommand(leaseListCmd)
	f := leaseListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = leaseListCmd.MarkFlagRequired("repo")
	flagreg.Bool(f, "all", "Include released and expired Leases")
}
