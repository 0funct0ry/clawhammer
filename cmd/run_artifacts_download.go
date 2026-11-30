package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// runArtifactsDownloadCmd: Download and extract a Run's Artifacts.
var runArtifactsDownloadCmd = &cobra.Command{
	Use:   "download <number>",
	Short: "Download and extract a Run's Artifacts into <dir>/<name>/",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := runNumber(args[0])
		if err != nil {
			return err
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		name, _ := f.GetString("name")
		out, _ := f.GetString("output")
		return client.RunArtifactsDownload(cmd.Context(), host, slug, n, name, out, cmd.OutOrStdout())
	},
}

func init() {
	runArtifactsCmd.AddCommand(runArtifactsDownloadCmd)
	f := runArtifactsDownloadCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "name", "Name")
	flagreg.String(f, "output", "Output file or directory")
	_ = runArtifactsDownloadCmd.MarkFlagRequired("repo")
}
