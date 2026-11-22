package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// orgCreateCmd creates an Organization; you become its owner.
var orgCreateCmd = &cobra.Command{
	Use:   "create <slug>",
	Short: "Create an Organization",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		name, _ := f.GetString("name")
		desc, _ := f.GetString("description")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.OrgCreate(cmd.Context(), host, args[0], name, desc, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	orgCmd.AddCommand(orgCreateCmd)
	f := orgCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "name", "Display name")
	flagreg.String(f, "description", "Description")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
