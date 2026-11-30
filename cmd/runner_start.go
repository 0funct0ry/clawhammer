package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/runner/standalone"
)

// runnerStartCmd: Run the claim loop of a registered Runner.
var runnerStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the Runner: claim Jobs and run them",
	Long: `Loads runner.toml (the clawhammer config directory, or the path given with --config) and claims
Jobs until interrupted. SIGINT or SIGTERM stops claiming and cancels running Jobs, which the server
requeues; a second signal exits at once. Labels are the detected OS and architecture plus the
configured ones plus --labels. Whether Jobs may use the shell executor is decided only by
allow_shell in runner.toml.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		n, _ := f.GetInt("concurrency")
		labels, _ := f.GetStringSlice("labels")
		return standalone.Start(cmd.Context(), standalone.StartOptions{ConfigPath: cfgFile, Concurrency: n, Labels: labels, Version: Version}, cmd.OutOrStdout())
	},
}

func init() {
	runnerCmd.AddCommand(runnerStartCmd)
	f := runnerStartCmd.Flags()
	flagreg.Int(f, "concurrency", 0, "Concurrent Jobs")
	flagreg.StringSlice(f, "labels", "Runner labels (repeatable)")
}
