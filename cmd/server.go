package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/web"
)

// serverCmd starts the clawhammer HTTP server.
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Run the clawhammer server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile, cmd.Flags())
		if err != nil {
			return err
		}
		if verbose {
			cfg.Log.Level = "debug"
		}
		return app.RunServer(cfg, app.BuildInfo{Version: Version, Commit: Commit}, web.Dist())
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	f := serverCmd.Flags()
	flagreg.String(f, "listen", "HTTP listen address (default 127.0.0.1:7420)")
	flagreg.String(f, "url", "Public base URL")
	flagreg.String(f, "data-dir", "Data directory")
	flagreg.String(f, "database", "Database URL")
	flagreg.String(f, "ssh-listen", "SSH listen address")
	flagreg.Bool(f, "no-migrate", "Do not run migrations on start")
	flagreg.String(f, "log-level", "Log level: debug, info, warn, error")
	flagreg.String(f, "log-format", "Log format: text or json")
}
