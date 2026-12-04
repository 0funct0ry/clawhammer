package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// releaseViewCmd prints one Release; without a tag, the Latest one.
var releaseViewCmd = &cobra.Command{
	Use:   "view [<tag>]",
	Short: "Show a Release (default: the Latest one)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tag := ""
		if len(args) == 1 {
			tag = args[0]
		}
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return releaseExit(cmd, client.ReleaseView(cmd.Context(), host, slug, tag, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq}))
	},
}

func init() {
	releaseCmd.AddCommand(releaseViewCmd)
	f := releaseViewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	_ = releaseViewCmd.MarkFlagRequired("repo")
}
