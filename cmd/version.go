package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Build information, injected with -ldflags by the Makefile.
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

// versionCmd prints build information.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display version information",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(cmd.OutOrStdout(), "clawhammer %s\ncommit: %s\nbuilt: %s\n", Version, Commit, BuildTime)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
