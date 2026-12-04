package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoMigrateCancelCmd stops a migration and drops its credential.
var repoMigrateCancelCmd = &cobra.Command{
	Use:   "cancel <migration-id>",
	Short: "Cancel a queued or running migration",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		del, _ := f.GetBool("delete-repo")
		return client.MigrateCancel(cmd.Context(), host, args[0], del, cmd.OutOrStdout())
	},
}

func init() {
	repoMigrateCmd.AddCommand(repoMigrateCancelCmd)
	f := repoMigrateCancelCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "delete-repo", "Also delete the half-imported Repository")
}
