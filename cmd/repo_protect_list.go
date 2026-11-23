package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoProtectListCmd lists a Repository's protection rules.
var repoProtectListCmd = &cobra.Command{
	Use:   "list <owner>/<repo>",
	Short: "List protection rules",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.ProtectList(cmd.Context(), host, args[0], output.Options{JSON: asJSON, JQ: jq}, cmd.OutOrStdout())
	},
}

func init() {
	repoProtectCmd.AddCommand(repoProtectListCmd)
	f := repoProtectListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
