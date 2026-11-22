package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoViewCmd prints a Repository's details.
var repoViewCmd = &cobra.Command{
	Use:   "view [owner/name]",
	Short: "Show a Repository",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		if len(args) == 1 {
			slug = args[0]
		}
		web, _ := f.GetBool("web")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.RepoView(cmd.Context(), host, slug, web, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	repoCmd.AddCommand(repoViewCmd)
	f := repoViewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "web", "Print the browser URL instead of the details (the binary never launches a browser)")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
