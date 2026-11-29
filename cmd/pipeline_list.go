package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// pipelineListCmd lists a Repository's Pipelines (needs a server).
var pipelineListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the Pipelines of a Repository",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		ref, _ := f.GetString("ref")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.PipelineList(cmd.Context(), host, slug, ref, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	pipelineCmd.AddCommand(pipelineListCmd)
	f := pipelineListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "ref", "Branch, tag or commit to read the Pipelines from (default: the default branch)")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = pipelineListCmd.MarkFlagRequired("repo")
}
