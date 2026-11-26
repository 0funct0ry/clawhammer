package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// migrateUpCmd applies pending migrations.
var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply pending migrations",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), false, func(_ *config.Config, st *store.Store) error {
			return app.MigrateUp(cmd.Context(), st, cmd.OutOrStdout())
		})
	},
}

func init() {
	migrateCmd.AddCommand(migrateUpCmd)
	flagreg.String(migrateUpCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(migrateUpCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
