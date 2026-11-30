package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runnerListCmd: List Runners.
var runnerListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Runners (site-wide, or of an Owner or Repository)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		owner, _ := f.GetString("owner")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RunnerList(cmd.Context(), host, client.CIScope{Repo: repo, Owner: owner}, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	runnerCmd.AddCommand(runnerListCmd)
	f := runnerListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
