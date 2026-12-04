package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoMirrorRetrustCmd forgets the pinned host key of an SSH push Mirror.
var repoMirrorRetrustCmd = &cobra.Command{
	Use:   "retrust <mirror-id>",
	Short: "Trust the SSH host key an SSH push Mirror sees next",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		if yes, _ := f.GetBool("yes"); !yes {
			return errors.New("this cannot be undone: confirm with --yes")
		}
		return client.MirrorAction(cmd.Context(), host, repo, args[0], "retrust", cmd.OutOrStdout())
	},
}

func init() {
	repoMirrorCmd.AddCommand(repoMirrorRetrustCmd)
	f := repoMirrorRetrustCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
	_ = repoMirrorRetrustCmd.MarkFlagRequired("repo")
}
