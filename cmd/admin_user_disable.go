package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminUserDisableCmd disables a User and signs them out everywhere.
var adminUserDisableCmd = &cobra.Command{
	Use:   "disable <username>",
	Short: "Disable a User",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), true, func(cfg *config.Config, st *store.Store) error {
			return app.DisableUser(cmd.Context(), cfg, st, args[0], cmd.OutOrStdout())
		})
	},
}

func init() {
	adminUserCmd.AddCommand(adminUserDisableCmd)
	flagreg.String(adminUserDisableCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(adminUserDisableCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
