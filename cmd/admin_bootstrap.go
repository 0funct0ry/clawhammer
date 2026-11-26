package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminBootstrapCmd performs first-run setup without the browser.
var adminBootstrapCmd = &cobra.Command{
	Use:   "bootstrap",
	Short: "Create the first site admin (headless setup)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		username, _ := f.GetString("username")
		email, _ := f.GetString("email")
		pw, err := app.ReadPasswordLine(cmd.InOrStdin())
		if err != nil {
			return err
		}
		return app.WithStore(cmd.Context(), cfgFile, f, true, func(cfg *config.Config, st *store.Store) error {
			return app.Bootstrap(cmd.Context(), cfg, st, username, email, pw, cmd.OutOrStdout())
		})
	},
}

func init() {
	adminCmd.AddCommand(adminBootstrapCmd)
	f := adminBootstrapCmd.Flags()
	flagreg.String(f, "username", "User name")
	flagreg.String(f, "email", "Email address")
	flagreg.Bool(f, "password-stdin", "Read password from stdin")
	flagreg.String(f, "data-dir", config.DataDirHelp())
	flagreg.String(f, "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
	_ = adminBootstrapCmd.MarkFlagRequired("username")
	_ = adminBootstrapCmd.MarkFlagRequired("email")
	_ = adminBootstrapCmd.MarkFlagRequired("password-stdin")
}
