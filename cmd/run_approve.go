package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// runApproveCmd: Approve a fork pull request Run that waits for approval.
var runApproveCmd = &cobra.Command{
	Use:   "approve <number>",
	Short: "Approve a fork pull request Run that waits for approval",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := runNumber(args[0])
		if err != nil {
			return err
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RunApprove(cmd.Context(), host, slug, n, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	runCmd.AddCommand(runApproveCmd)
	f := runApproveCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = runApproveCmd.MarkFlagRequired("repo")
}
