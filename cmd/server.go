package cmd

import (
	"os"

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
	Long: `Run the clawhammer server.

Config file (first found wins): --config, ./clawhammer.toml,
$XDG_CONFIG_HOME/clawhammer/clawhammer.toml (default ~/.config/clawhammer/clawhammer.toml),
/etc/clawhammer/clawhammer.toml. The data directory is never searched.
Precedence: flags > environment (CLAWHAMMER_*) > config file > defaults.

Data directory: $XDG_DATA_HOME/clawhammer, or ~/.local/share/clawhammer when
XDG_DATA_HOME is unset or relative (override: --data-dir, server.data_dir).
It holds the SQLite database (clawhammer.db), repos/, blobs/, ssh/ and master.key.
The startup log reports the config file and data directory actually in use.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile, cmd.Flags())
		if err != nil {
			return err
		}
		if verbose {
			cfg.Log.Level = "debug"
		}
		info := app.BuildInfo{Version: Version, Commit: Commit, BuildTime: BuildTime}
		app.PrintBanner(os.Stderr, cfg, info, app.ColorEnabled(os.Stderr))
		return app.RunServer(cfg, info, web.Dist())
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	f := serverCmd.Flags()
	flagreg.String(f, "listen", "HTTP listen address (default 127.0.0.1:7420)")
	flagreg.String(f, "url", "Public base URL")
	flagreg.String(f, "data-dir", config.DataDirHelp())
	flagreg.String(f, "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
	flagreg.String(f, "ssh-listen", "SSH listen address")
	flagreg.String(f, "banner-style", "Startup banner style: compact (default), full or off")
	flagreg.Bool(f, "no-banner", "Do not print the startup banner")
	flagreg.Bool(f, "no-migrate", "Do not run migrations on start")
	flagreg.String(f, "log-level", "Log level: debug, info, warn, error")
	flagreg.String(f, "log-format", "Log format: text or json")
}
