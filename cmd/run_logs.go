package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// runLogsCmd prints (or tails) the logs of a Run.
var runLogsCmd = &cobra.Command{
	Use:   "logs <number>",
	Short: "Print the logs of a Run, or follow a running Job",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := runNumber(args[0])
		if err != nil {
			return err
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		job, _ := f.GetString("job")
		follow, _ := f.GetBool("follow")
		return client.RunLogs(cmd.Context(), host, slug, n, job, follow, cmd.OutOrStdout())
	},
}

func init() {
	runCmd.AddCommand(runLogsCmd)
	f := runLogsCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "job", "Job key")
	flagreg.Bool(f, "follow", "Follow live output")
	_ = runLogsCmd.MarkFlagRequired("repo")
}
