package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// releaseDeleteCmd deletes a Release and, on request, its tag.
var releaseDeleteCmd = &cobra.Command{
	Use:   "delete <tag>",
	Short: "Delete a Release (--cleanup-tag also deletes its tag)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		cleanup, _ := f.GetBool("cleanup-tag")
		if yes, _ := f.GetBool("yes"); !yes {
			return fmt.Errorf("deleting the Release %s needs --yes", args[0])
		}
		return releaseExit(cmd, client.ReleaseDelete(cmd.Context(), host, slug, args[0], cleanup, cmd.OutOrStdout()))
	},
}

func init() {
	releaseCmd.AddCommand(releaseDeleteCmd)
	f := releaseDeleteCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
	flagreg.Bool(f, "cleanup-tag", "Also delete the Release's tag")
	_ = releaseDeleteCmd.MarkFlagRequired("repo")
}
