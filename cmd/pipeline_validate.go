package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
)

// pipelineValidateCmd validates Pipeline files offline.
var pipelineValidateCmd = &cobra.Command{
	Use:   "validate [files...]",
	Short: "Validate Pipeline files (exit 0 valid, 2 errors, 1 other problem)",
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		wd, _ := os.Getwd()
		code := validate.RunCLI(wd, args, asJSON, cmd.OutOrStdout(), cmd.ErrOrStderr())
		if code != 0 {
			cmd.SilenceErrors = true
			return &cliexit.Error{Code: code}
		}
		return nil
	},
}

func init() {
	pipelineCmd.AddCommand(pipelineValidateCmd)
	flagreg.Bool(pipelineValidateCmd.Flags(), "json", "JSON output")
}
