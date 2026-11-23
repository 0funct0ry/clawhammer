package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// prCommentCmd comments on a Pull Request, optionally on a line of a file.
var prCommentCmd = &cobra.Command{
	Use:   "comment <number>",
	Short: "Comment on a Pull Request, or on a line of a file in it",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		body, _ := f.GetString("body")
		file, _ := f.GetString("file")
		path, _ := f.GetString("path")
		line, _ := f.GetInt("line")
		start, _ := f.GetInt("start-line")
		side, _ := f.GetString("side")
		n, err := prNumber(args[0])
		if err != nil {
			return err
		}
		text, err := readBody(body, file)
		if err != nil {
			return err
		}
		return client.PullComment(cmd.Context(), host, repo, n, client.PullCommentOptions{Body: text, Path: path, Line: line, StartLine: start, Side: side},
			cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prCommentCmd)
	f := prCommentCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "body", "Comment text (Markdown)")
	flagreg.String(f, "file", "Read the comment text from a file")
	flagreg.String(f, "path", "File path to comment on")
	flagreg.Int(f, "line", 0, "Line number to comment on")
	flagreg.Int(f, "start-line", 0, "First line of a multi-line comment")
	flagreg.StringDefault(f, "side", "right", "Diff side to comment on: left or right")
}
