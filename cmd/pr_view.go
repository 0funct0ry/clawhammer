package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// prViewCmd shows one Pull Request.
var prViewCmd = &cobra.Command{
	Use:   "view <number>",
	Short: "Show a Pull Request with its mergeability and comments",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		web, _ := f.GetBool("web")
		n, err := prNumber(args[0])
		if err != nil {
			return err
		}
		return client.PullView(cmd.Context(), host, repo, n, web, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prViewCmd)
	f := prViewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.Bool(f, "web", "Print the browser URL instead")
}
