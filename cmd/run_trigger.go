package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runTriggerCmd starts a Pipeline by hand.
var runTriggerCmd = &cobra.Command{
	Use:   "trigger <pipeline>",
	Short: "Start a Pipeline manually; with --wait, exit non-zero if the Run fails",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		ref, _ := f.GetString("ref")
		inputs, _ := f.GetStringSlice("input")
		wait, _ := f.GetBool("wait")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RunTrigger(cmd.Context(), host, slug, args[0], ref, inputs, wait, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	runCmd.AddCommand(runTriggerCmd)
	f := runTriggerCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "ref", "Branch or tag to run on (default: the default branch)")
	flagreg.StringSlice(f, "input", "Manual input key=value (repeatable)")
	flagreg.Bool(f, "wait", "Wait for completion")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = runTriggerCmd.MarkFlagRequired("repo")
}
