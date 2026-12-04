package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoMirrorRemoveCmd removes a Mirror and its credential.
var repoMirrorRemoveCmd = &cobra.Command{
	Use:   "remove <mirror-id>",
	Short: "Remove a Mirror (a pull Mirror's Repository becomes writable)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		if yes, _ := f.GetBool("yes"); !yes {
			return errors.New("this cannot be undone: confirm with --yes")
		}
		return client.MirrorAction(cmd.Context(), host, repo, args[0], "remove", cmd.OutOrStdout())
	},
}

func init() {
	repoMirrorCmd.AddCommand(repoMirrorRemoveCmd)
	f := repoMirrorRemoveCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
	_ = repoMirrorRemoveCmd.MarkFlagRequired("repo")
}
