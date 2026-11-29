package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runListCmd lists a Repository's Runs.
var runListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the Runs of a Repository",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		pipeline, _ := f.GetString("pipeline")
		branch, _ := f.GetString("branch")
		status, _ := f.GetString("status")
		limit, _ := f.GetInt("limit")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RunList(cmd.Context(), host, slug, pipeline, branch, status, limit, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	runCmd.AddCommand(runListCmd)
	f := runListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "pipeline", "Pipeline name")
	flagreg.String(f, "branch", "Branch")
	flagreg.String(f, "status", "Filter by status: queued, running, success, failure, cancelled, timed_out or skipped")
	flagreg.Int(f, "limit", 30, "Maximum results")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = runListCmd.MarkFlagRequired("repo")
}
