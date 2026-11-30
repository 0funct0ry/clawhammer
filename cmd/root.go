package cmd

import (
	"errors"
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

var (
	cfgFile string
	verbose bool
)

// rootCmd is the base command; it does nothing without a subcommand.
var rootCmd = &cobra.Command{
	Use:   "clawhammer",
	Short: "Self-hosted Git hosting and CI/CD for humans and AI coding agents",
	Long: `clawhammer is a single-binary forge: Git hosting, Pull Requests, Pipelines
and Agent collaboration. Run "clawhammer server" to start it.

Configuration precedence: flags > environment (CLAWHAMMER_*, "__" for nesting,
e.g. CLAWHAMMER_DATABASE__URL) > config file > defaults.

Config file (first one found wins; files are never merged):
  1. --config <path>
  2. ./clawhammer.toml
  3. $XDG_CONFIG_HOME/clawhammer/clawhammer.toml
     (~/.config/clawhammer/clawhammer.toml when XDG_CONFIG_HOME is unset or relative)
  4. /etc/clawhammer/clawhammer.toml
The data directory is never searched, so server.data_dir can be set in the file.

Data directory (database, repositories, blobs, SSH host key, master.key):
  $XDG_DATA_HOME/clawhammer when XDG_DATA_HOME is an absolute path,
  otherwise ~/.local/share/clawhammer. Override with --data-dir or server.data_dir.
  The SQLite database is <data-dir>/clawhammer.db unless --database is set.

Client credentials ("clawhammer auth login") are stored in
$XDG_CONFIG_HOME/clawhammer/hosts.toml (default ~/.config/clawhammer/hosts.toml).`,
	SilenceUsage:  true,
	SilenceErrors: false,
}

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var ee *cliexit.Error
		if errors.As(err, &ee) {
			os.Exit(ee.Code)
		}
		var ue *output.UsageError // a malformed --jq expression is a usage error (exit 2)
		if errors.As(err, &ue) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = Version
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	pf := rootCmd.PersistentFlags()
	flagreg.StringVar(pf, &cfgFile, "config", "Config file path ("+config.ConfigSearchHelp+")")
	flagreg.BoolVar(pf, &verbose, "verbose", "Verbose logging")
}
