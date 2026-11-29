package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/pipeline/convert"
)

// pipelineConvertCmd converts a Pipeline file between YAML and TOML.
var pipelineConvertCmd = &cobra.Command{
	Use:   "convert FILE",
	Short: "Convert a Pipeline file to YAML or TOML (canonical output; comments are not preserved)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		to, _ := cmd.Flags().GetString("to")
		inPlace, _ := cmd.Flags().GetBool("in-place")
		if code := convert.RunCLI(args[0], to, inPlace, cmd.OutOrStdout(), cmd.ErrOrStderr()); code != 0 {
			cmd.SilenceErrors = true
			return &cliexit.Error{Code: code}
		}
		return nil
	},
}

func init() {
	pipelineCmd.AddCommand(pipelineConvertCmd)
	f := pipelineConvertCmd.Flags()
	flagreg.String(f, "to", "Target format: yaml or toml")
	flagreg.Bool(f, "in-place", "Write the converted file next to the original")
	_ = pipelineConvertCmd.MarkFlagRequired("to")
}
