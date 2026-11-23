package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// prCreateCmd opens a Pull Request.
var prCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Open a Pull Request from a branch",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		var o client.PullCreateOptions
		o.Title, _ = f.GetString("title")
		o.Body, _ = f.GetString("body")
		o.Head, _ = f.GetString("head")
		o.Base, _ = f.GetString("base")
		o.Draft, _ = f.GetBool("draft")
		o.Fill, _ = f.GetBool("fill")
		o.Web, _ = f.GetBool("web")
		return client.PullCreate(cmd.Context(), host, repo, o, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prCreateCmd)
	f := prCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "title", "Title")
	flagreg.String(f, "body", "Body text")
	flagreg.String(f, "head", "Head branch (default: the checked-out branch)")
	flagreg.String(f, "base", "Base branch (default: the Repository's default branch)")
	flagreg.Bool(f, "draft", "Open as a draft")
	flagreg.Bool(f, "fill", "Fill title and body from commits")
	flagreg.Bool(f, "web", "Print the browser URL of the compare page instead")
}
