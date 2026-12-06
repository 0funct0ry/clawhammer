package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// planSubmitCmd Propose a Plan (JSON from --file or stdin) on an Issue
var planSubmitCmd = &cobra.Command{
	Use:   "submit <issue>",
	Short: "Propose a Plan (JSON from --file or stdin) on an Issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		file, _ := f.GetString("file")
		return client.PlanSubmit(cmd.Context(), host, repo, args[0], file, cmd.InOrStdin(), cmd.OutOrStdout(), o)
	},
}

func init() {
	planCmd.AddCommand(planSubmitCmd)
	f := planSubmitCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = planSubmitCmd.MarkFlagRequired("repo")
	flagreg.String(f, "file", "Read the Plan from a file (- or omitted = stdin)")
}
