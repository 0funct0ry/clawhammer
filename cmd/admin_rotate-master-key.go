package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminRotateMasterKeyCmd re-encrypts every Secret under a new master.key.
var adminRotateMasterKeyCmd = &cobra.Command{
	Use:   "rotate-master-key",
	Short: "Generate a new master.key and re-encrypt all Secrets (stop the server first)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), true, func(cfg *config.Config, st *store.Store) error {
			return app.RotateMasterKey(cmd.Context(), cfg, st, cmd.OutOrStdout())
		})
	},
}

func init() {
	adminCmd.AddCommand(adminRotateMasterKeyCmd)
	flagreg.String(adminRotateMasterKeyCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(adminRotateMasterKeyCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
