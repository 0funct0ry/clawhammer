package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// releaseDownloadCmd downloads assets (sha256-verified) or the source archive of a Release.
var releaseDownloadCmd = &cobra.Command{
	Use:   "download <tag>",
	Short: "Download a Release's assets or source archive (tag \"latest\" is allowed)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		pattern, _ := f.GetString("pattern")
		dir, _ := f.GetString("output")
		archive, _ := f.GetString("archive")
		replace, _ := f.GetBool("replace")
		return releaseExit(cmd, client.ReleaseDownload(cmd.Context(), host, slug, args[0], pattern, dir, archive, replace, cmd.OutOrStdout()))
	},
}

func init() {
	releaseCmd.AddCommand(releaseDownloadCmd)
	f := releaseDownloadCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "pattern", "Branch or tag glob, or glob of assets")
	flagreg.String(f, "output", "Output file or directory")
	flagreg.String(f, "archive", "Download the source archive instead of an asset: zip or tar.gz")
	flagreg.Bool(f, "replace", "Replace an existing file or asset")
	_ = releaseDownloadCmd.MarkFlagRequired("repo")
}
