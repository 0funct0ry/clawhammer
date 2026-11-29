package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/pipeline/schema"
)

// pipelineSchemaCmd prints the embedded Pipeline JSON Schema; it works offline.
var pipelineSchemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Print the Pipeline JSON Schema",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := cmd.OutOrStdout().Write(schema.JSON)
		return err
	},
}

func init() { pipelineCmd.AddCommand(pipelineSchemaCmd) }
