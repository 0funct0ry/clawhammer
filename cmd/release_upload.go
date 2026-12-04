package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// releaseUploadCmd streams files from disk to a Release, one request per file.
var releaseUploadCmd = &cobra.Command{
	Use:   "upload <tag> <file>...",
	Short: "Upload files to a Release as assets",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		replace, _ := f.GetBool("replace")
		return releaseExit(cmd, client.ReleaseUpload(cmd.Context(), host, slug, args[0], args[1:], replace, cmd.OutOrStdout(), cmd.ErrOrStderr()))
	},
}

func init() {
	releaseCmd.AddCommand(releaseUploadCmd)
	f := releaseUploadCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "replace", "Replace an existing file or asset")
	_ = releaseUploadCmd.MarkFlagRequired("repo")
}
