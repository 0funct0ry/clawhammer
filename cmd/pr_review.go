package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// readBody returns the text of --body, or the contents of the --file path.
func readBody(body, file string) (string, error) {
	if file == "" {
		return body, nil
	}
	if body != "" {
		return "", fmt.Errorf("use --body or --file, not both")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

// prReviewCmd submits a review of a Pull Request.
var prReviewCmd = &cobra.Command{
	Use:   "review <number>",
	Short: "Approve, request changes on, or comment on a Pull Request",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		approve, _ := f.GetBool("approve")
		changes, _ := f.GetBool("request-changes")
		body, _ := f.GetString("body")
		file, _ := f.GetString("file")
		comment, _ := f.GetString("comment")
		n, err := prNumber(args[0])
		if err != nil {
			return err
		}
		text, err := readBody(body, file)
		if err != nil {
			return err
		}
		if comment != "" {
			if text != "" {
				return fmt.Errorf("use --comment or --body, not both")
			}
			text = comment
		}
		return client.PullReview(cmd.Context(), host, repo, n, client.PullReviewOptions{Approve: approve, RequestChanges: changes, Body: text},
			cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	prCmd.AddCommand(prReviewCmd)
	f := prReviewCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.Bool(f, "approve", "Approve the Pull Request")
	flagreg.Bool(f, "request-changes", "Request changes (needs --body)")
	flagreg.String(f, "comment", "Submit a review that only comments, with this text")
	flagreg.String(f, "body", "Review summary (Markdown)")
	flagreg.String(f, "file", "Read the review summary from a file")
}
