package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// planRequestChangesCmd Request changes on the latest Plan revision
var planRequestChangesCmd = &cobra.Command{
	Use:   "request-changes <issue>",
	Short: "Request changes on the latest Plan revision",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		note, _ := f.GetString("note")
		return client.PlanDecide(cmd.Context(), host, repo, args[0], "request_changes", note, cmd.OutOrStdout(), o)
	},
}

func init() {
	planCmd.AddCommand(planRequestChangesCmd)
	f := planRequestChangesCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = planRequestChangesCmd.MarkFlagRequired("repo")
	flagreg.String(f, "note", "What should change (required)")
	_ = planRequestChangesCmd.MarkFlagRequired("note")
}
