package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// trajectoryUploadCmd uploads a JSONL Trajectory and attaches it to a Pull Request or Run.
var trajectoryUploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload a Trajectory (JSON Lines from --file or stdin) and attach it to a Pull Request or Run",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		file, _ := f.GetString("file")
		pr, _ := f.GetInt("pr")
		run, _ := f.GetInt("run")
		return client.TrajectoryUpload(cmd.Context(), host, repo, pr, run, file, cmd.InOrStdin(), cmd.OutOrStdout(), o)
	},
}

func init() {
	trajectoryCmd.AddCommand(trajectoryUploadCmd)
	f := trajectoryUploadCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = trajectoryUploadCmd.MarkFlagRequired("repo")
	flagreg.String(f, "file", "Read the Trajectory from a file (- or omitted = stdin)")
	flagreg.Int(f, "pr", 0, "Pull Request number")
	flagreg.Int(f, "run", 0, "Run number")
}
