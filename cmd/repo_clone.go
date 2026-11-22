package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoCloneCmd clones a Repository with the built-in Git engine (no git binary needed).
var repoCloneCmd = &cobra.Command{
	Use:   "clone <owner/name> [directory]",
	Short: "Clone a Repository (built in, no git needed)",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		branch, _ := f.GetString("branch")
		depth, _ := f.GetInt("depth")
		ssh, _ := f.GetBool("ssh")
		dir := ""
		if len(args) == 2 {
			dir = args[1]
		}
		return client.RepoClone(cmd.Context(), host, args[0], dir, branch, depth, ssh, cmd.OutOrStdout())
	},
}

func init() {
	repoCmd.AddCommand(repoCloneCmd)
	f := repoCloneCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "branch", "Branch")
	flagreg.Int(f, "depth", 0, "Shallow clone depth")
	flagreg.Bool(f, "ssh", "Use SSH for the clone URL")
}
