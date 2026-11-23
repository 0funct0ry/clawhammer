package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoWatchCmd sets or clears your subscription to a Repository.
var repoWatchCmd = &cobra.Command{
	Use:   "watch <owner>/<repo>",
	Short: "Watch a Repository (--mode none stops watching)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		mode, _ := f.GetString("mode")
		return client.RepoWatch(cmd.Context(), host, args[0], mode, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoWatchCmd)
	f := repoWatchCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "mode", "Watch mode: participating, all, ignore or custom")
	_ = f.Set("mode", "all")
}
