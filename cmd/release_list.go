package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// releaseListCmd lists the Releases of a Repository.
var releaseListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the Releases of a Repository",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		limit, _ := f.GetInt("limit")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return releaseExit(cmd, client.ReleaseList(cmd.Context(), host, slug, limit, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq}))
	},
}

func init() {
	releaseCmd.AddCommand(releaseListCmd)
	f := releaseListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Int(f, "limit", 30, "Maximum results")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = releaseListCmd.MarkFlagRequired("repo")
}
