package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoMirrorSyncCmd requests an immediate sync of a Mirror.
var repoMirrorSyncCmd = &cobra.Command{
	Use:   "sync <mirror-id>",
	Short: "Sync a Mirror now, ignoring any failure backoff",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		return client.MirrorAction(cmd.Context(), host, repo, args[0], "sync", cmd.OutOrStdout())
	},
}

func init() {
	repoMirrorCmd.AddCommand(repoMirrorSyncCmd)
	f := repoMirrorSyncCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	_ = repoMirrorSyncCmd.MarkFlagRequired("repo")
}
