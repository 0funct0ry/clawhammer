package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoMigrateStatusCmd shows a migration by id or by Repository.
var repoMigrateStatusCmd = &cobra.Command{
	Use:   "status <migration-id | owner/repo>",
	Short: "Show the progress of a migration",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.MigrateStatus(cmd.Context(), host, args[0], cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	repoMigrateCmd.AddCommand(repoMigrateStatusCmd)
	f := repoMigrateStatusCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
