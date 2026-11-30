package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runFailuresCmd prints the structured failures of a Run.
var runFailuresCmd = &cobra.Command{
	Use:   "failures [<run number or id>]",
	Short: "Print the structured failures of a Run (default: the most recent Run)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ref := ""
		if len(args) == 1 {
			ref = args[0]
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		job, _ := f.GetString("job")
		format, _ := f.GetString("format")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		err := client.RunFailures(cmd.Context(), host, slug, ref, job, format, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
		var api *client.APIError
		if errors.As(err, &api) && api.Status == 404 {
			cmd.PrintErrln(err)
			return &cliexit.Error{Code: 4}
		}
		return err
	},
}

func init() {
	runCmd.AddCommand(runFailuresCmd)
	f := runFailuresCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "job", "Job key")
	flagreg.String(f, "format", "Output format")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = runFailuresCmd.MarkFlagRequired("repo")
}
