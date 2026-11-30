package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/runner/standalone"
)

// runnerRegisterCmd: Register this machine as a Runner with a registration token.
var runnerRegisterCmd = &cobra.Command{
	Use:   "register",
	Short: "Register this machine as a Runner and write runner.toml",
	Long: `Exchanges a one-time registration token (shown when you create a Runner in the web UI) for a
Runner token and writes it to runner.toml (mode 0600) in the clawhammer config directory, or to the
path given with --config. It starts nothing: run "clawhammer runner start" next.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		url, _ := f.GetString("url")
		token, _ := f.GetString("token")
		name, _ := f.GetString("name")
		labels, _ := f.GetStringSlice("labels")
		return standalone.Register(cmd.Context(), standalone.RegisterOptions{URL: url, Token: token, Name: name, Labels: labels, Version: Version, ConfigPath: cfgFile}, cmd.OutOrStdout())
	},
}

func init() {
	runnerCmd.AddCommand(runnerRegisterCmd)
	f := runnerRegisterCmd.Flags()
	flagreg.String(f, "url", "URL (public base URL, or server URL)")
	flagreg.String(f, "token", "Token")
	flagreg.String(f, "name", "Name")
	flagreg.StringSlice(f, "labels", "Runner labels (repeatable)")
	_ = runnerRegisterCmd.MarkFlagRequired("url")
	_ = runnerRegisterCmd.MarkFlagRequired("token")
}
