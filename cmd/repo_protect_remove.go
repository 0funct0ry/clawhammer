package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoProtectRemoveCmd deletes a protection rule by kind and pattern.
var repoProtectRemoveCmd = &cobra.Command{
	Use:   "remove <owner>/<repo>",
	Short: "Remove a protection rule",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		kind, _ := f.GetString("kind")
		pattern, _ := f.GetString("pattern")
		return client.ProtectRemove(cmd.Context(), host, args[0], kind, pattern, cmd.OutOrStdout())
	},
}

func init() {
	repoProtectCmd.AddCommand(repoProtectRemoveCmd)
	f := repoProtectRemoveCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "kind", "Rule kind: branch or tag")
	_ = f.Set("kind", "branch")
	flagreg.String(f, "pattern", "Branch or tag glob of the rule to remove")
	_ = repoProtectRemoveCmd.MarkFlagRequired("pattern")
}
