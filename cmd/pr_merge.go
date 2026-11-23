package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// prMergeCmd merges a Pull Request.
var prMergeCmd = &cobra.Command{
	Use:   "merge <number>",
	Short: "Merge a Pull Request (merge, squash, rebase or ff)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		var o client.PullMergeOptions
		o.Strategy, _ = f.GetString("strategy")
		o.Title, _ = f.GetString("title")
		o.Body, _ = f.GetString("body")
		o.DeleteBranch, _ = f.GetBool("delete-branch")
		n, err := prNumber(args[0])
		if err != nil {
			return err
		}
		return client.PullMerge(cmd.Context(), host, repo, n, o, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prMergeCmd)
	f := prMergeCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "strategy", "Merge strategy: merge, squash, rebase, ff")
	flagreg.String(f, "title", "Commit title for merge and squash")
	flagreg.String(f, "body", "Commit body for merge and squash")
	flagreg.Bool(f, "delete-branch", "Delete the head branch after merging")
}
