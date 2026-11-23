package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// issueNumberArg parses "<number>" or "#<number>".
func issueNumberArg(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimPrefix(s, "#"))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("issue number must be a positive integer, got %q", s)
	}
	return n, nil
}

// issueLockCmd locks or unlocks an Issue's conversation.
var issueLockCmd = &cobra.Command{
	Use:   "lock <number>",
	Short: "Lock or unlock an Issue's conversation",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		n, err := issueNumberArg(args[0])
		if err != nil {
			return err
		}
		unlock, _ := f.GetBool("unlock")
		reason, _ := f.GetString("reason")
		return client.IssueLock(cmd.Context(), host, repo, n, unlock, reason, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	issueCmd.AddCommand(issueLockCmd)
	f := issueLockCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.String(f, "reason", "Lock reason: off-topic, too heated, resolved or spam")
	flagreg.Bool(f, "unlock", "Unlock the conversation instead of locking it")
}
