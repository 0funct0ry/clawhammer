package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// orgViewCmd shows an Organization with its members and Teams.
var orgViewCmd = &cobra.Command{
	Use:   "view <org>",
	Short: "Show an Organization, its members and Teams",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.OrgView(cmd.Context(), host, args[0], cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	orgCmd.AddCommand(orgViewCmd)
	f := orgViewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
