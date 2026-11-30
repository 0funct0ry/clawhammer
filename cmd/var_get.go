package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// varGetCmd: Print a Variable's value.
var varGetCmd = &cobra.Command{
	Use:   "get NAME",
	Short: "Print a Variable's value",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		owner, _ := f.GetString("owner")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.VarGet(cmd.Context(), host, client.CIScope{Repo: repo, Owner: owner}, args[0], cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	varCmd.AddCommand(varGetCmd)
	f := varGetCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
