package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/pipeline/dryrun"
)

// pipelineDryrunCmd plans the Job tree for a simulated event, offline.
var pipelineDryrunCmd = &cobra.Command{
	Use:   "dryrun [files...]",
	Short: "Show which Jobs a simulated event would run (no execution)",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		ev, _ := f.GetString("event")
		ref, _ := f.GetString("ref")
		in, _ := f.GetStringSlice("input")
		paths, _ := f.GetStringSlice("path")
		asJSON, _ := f.GetBool("json")
		exec, _ := f.GetBool("exec")
		wd, _ := os.Getwd()
		code := dryrun.Run(dryrun.Options{Dir: wd, Files: args, Event: ev, Ref: ref, Inputs: in, Paths: paths, JSON: asJSON, Exec: exec},
			cmd.OutOrStdout(), cmd.ErrOrStderr())
		if code != 0 {
			cmd.SilenceErrors = true
			return &cliexit.Error{Code: code}
		}
		return nil
	},
}

func init() {
	pipelineCmd.AddCommand(pipelineDryrunCmd)
	f := pipelineDryrunCmd.Flags()
	flagreg.StringDefault(f, "event", "push", "Simulated event: push, pull_request, manual, schedule, webhook or agent")
	flagreg.StringDefault(f, "ref", "main", "Simulated ref (branch name, or refs/tags/v1.0); for pull_request the base branch")
	flagreg.StringSlice(f, "input", "Manual input key=value (repeatable)")
	flagreg.StringSlice(f, "path", "Changed file for path filters (repeatable)")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.Bool(f, "exec", "Execute the plan locally (arrives in M13)")
}
