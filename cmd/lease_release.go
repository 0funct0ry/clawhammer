package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// leaseReleaseCmd release your lease, or break another principal's as a repository admin or sponsor.
var leaseReleaseCmd = &cobra.Command{
	Use:   "release <id>",
	Short: "Release your Lease, or break another Principal's as a Repository admin or Sponsor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		brk, _ := f.GetBool("break")
		return client.LeaseRelease(cmd.Context(), host, repo, args[0], brk, cmd.OutOrStdout(), o)
	},
}

func init() {
	leaseCmd.AddCommand(leaseReleaseCmd)
	f := leaseReleaseCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = leaseReleaseCmd.MarkFlagRequired("repo")
	flagreg.Bool(f, "break", "Break the Lease of another Principal (admins and Sponsors)")
}
