package cmd

import "github.com/spf13/cobra"

// runArtifactsCmd groups Artifact commands of a Run.
var runArtifactsCmd = &cobra.Command{
	Use:   "artifacts",
	Short: "List and download the Artifacts of a Run",
}

func init() { runCmd.AddCommand(runArtifactsCmd) }
