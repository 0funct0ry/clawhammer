package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminUserListCmd lists all Users.
var adminUserListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Users",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), true, func(cfg *config.Config, st *store.Store) error {
			return app.ListUsers(cmd.Context(), cfg, st, cmd.OutOrStdout())
		})
	},
}

func init() {
	adminUserCmd.AddCommand(adminUserListCmd)
	flagreg.String(adminUserListCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(adminUserListCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
