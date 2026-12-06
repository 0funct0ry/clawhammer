package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminRepoCheckCmd verifies a Repository's objects, refs and connectivity (an in-tree fsck).
var adminRepoCheckCmd = &cobra.Command{
	Use:   "check <owner>/<repo>",
	Short: "Verify object hashes, ref targets and connectivity of a Repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), false, func(cfg *config.Config, st *store.Store) error {
			return app.RepoCheck(cmd.Context(), cfg, st, args[0], cmd.OutOrStdout())
		})
	},
}

func init() {
	adminRepoCmd.AddCommand(adminRepoCheckCmd)
	flagreg.String(adminRepoCheckCmd.Flags(), "data-dir", config.DataDirHelp())
	flagreg.String(adminRepoCheckCmd.Flags(), "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
}
