package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runRerunCmd re-runs a completed Run as a new Run.
var runRerunCmd = &cobra.Command{
	Use:   "rerun <number>",
	Short: "Re-run a completed Run as a new Run (--failed: only the failed Jobs)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := runNumber(args[0])
		if err != nil {
			return err
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		failed, _ := f.GetBool("failed")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RunRerun(cmd.Context(), host, slug, n, failed, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	runCmd.AddCommand(runRerunCmd)
	f := runRerunCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "failed", "Re-run only the failed Jobs")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = runRerunCmd.MarkFlagRequired("repo")
}
