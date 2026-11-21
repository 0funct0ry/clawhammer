package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/flagreg"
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
and Agent collaboration. Run "clawhammer server" to start it.`,
	SilenceUsage:  true,
	SilenceErrors: false,
}

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = Version
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	pf := rootCmd.PersistentFlags()
	flagreg.StringVar(pf, &cfgFile, "config", "Config file path")
	flagreg.BoolVar(pf, &verbose, "verbose", "Verbose logging")
}
