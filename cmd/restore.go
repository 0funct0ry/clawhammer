package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// restoreCmd rebuilds an instance from a dump archive.
var restoreCmd = &cobra.Command{
	Use:   "restore <archive>",
	Short: "Restore a dump into an empty data directory and database (SQLite or Postgres)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// --config names where the archived config file is written, so it need not exist yet.
		load := cfgFile
		if load != "" {
			if _, err := os.Stat(load); err != nil {
				load = ""
			}
		}
		cfg, err := config.Load(load, cmd.Flags())
		if err != nil {
			return err
		}
		force, _ := cmd.Flags().GetBool("force")
		return app.Restore(cmd.Context(), cfg, app.RestoreOptions{Archive: args[0], ConfigPath: cfgFile, Force: force, Version: Version},
			cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
	f := restoreCmd.Flags()
	flagreg.String(f, "data-dir", config.DataDirHelp())
	flagreg.String(f, "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
	flagreg.Bool(f, "force", "Overwrite existing data instead of refusing a non-empty instance")
}
