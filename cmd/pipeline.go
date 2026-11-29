package cmd

import "github.com/spf13/cobra"

// pipelineCmd groups Pipeline commands.
var pipelineCmd = &cobra.Command{
	Use:   "pipeline",
	Short: "Validate, convert and simulate Pipelines",
}

func init() { rootCmd.AddCommand(pipelineCmd) }
