package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// migrateStatusCmd lists applied and pending migrations.
var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show applied and pending migrations",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), false, func(_ *config.Config, st *store.Store) error {
			return app.MigrateStatus(cmd.Context(), st, cmd.OutOrStdout())
		})
	},
}

func init() {
	migrateCmd.AddCommand(migrateStatusCmd)
	flagreg.String(migrateStatusCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(migrateStatusCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
