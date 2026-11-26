package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminUserPromoteCmd makes a User a site admin.
var adminUserPromoteCmd = &cobra.Command{
	Use:   "promote <username>",
	Short: "Make a User a site admin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), true, func(cfg *config.Config, st *store.Store) error {
			return app.PromoteUser(cmd.Context(), cfg, st, args[0], cmd.OutOrStdout())
		})
	},
}

func init() {
	adminUserCmd.AddCommand(adminUserPromoteCmd)
	flagreg.String(adminUserPromoteCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(adminUserPromoteCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
