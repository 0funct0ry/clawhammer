package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoProtectAddCmd creates a protection rule for a branch or tag pattern.
var repoProtectAddCmd = &cobra.Command{
	Use:   "add <owner>/<repo>",
	Short: "Protect branches or tags matching a pattern",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		kind, _ := f.GetString("kind")
		pattern, _ := f.GetString("pattern")
		approvals, _ := f.GetInt("required-approvals")
		checks, _ := f.GetStringSlice("required-check")
		bypass, _ := f.GetStringSlice("bypass")
		b := func(n string) bool { v, _ := f.GetBool(n); return v }
		rules := map[string]any{
			"block_force_push": b("block-force-push"), "block_deletion": b("block-deletion"),
			"require_pr": b("require-pr"), "required_approvals": approvals,
			"require_human_approval": b("require-human-approval"), "dismiss_stale_approvals": b("dismiss-stale"),
			"require_codeowner_review": b("require-codeowner-review"), "required_checks": checks,
			"require_signed_commits": b("require-signed"), "require_linear_history": b("require-linear-history"),
			"bypass": bypass,
		}
		return client.ProtectAdd(cmd.Context(), host, args[0], kind, pattern, rules, cmd.OutOrStdout())
	},
}

func init() {
	repoProtectCmd.AddCommand(repoProtectAddCmd)
	f := repoProtectAddCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "kind", "Rule kind: branch or tag")
	_ = f.Set("kind", "branch")
	flagreg.String(f, "pattern", "Branch or tag glob, for example main or release/*")
	flagreg.Bool(f, "block-force-push", "Block non-fast-forward pushes")
	flagreg.Bool(f, "block-deletion", "Block deleting the ref")
	flagreg.Bool(f, "require-pr", "Require a Pull Request (no direct pushes)")
	flagreg.Int(f, "required-approvals", 0, "Approvals needed to merge")
	flagreg.Bool(f, "require-human-approval", "Require an approval from a User")
	flagreg.Bool(f, "dismiss-stale", "Dismiss approvals on new pushes")
	flagreg.Bool(f, "require-codeowner-review", "Require a code owner approval")
	flagreg.StringSlice(f, "required-check", "Required check pipeline/job (repeatable)")
	flagreg.Bool(f, "require-signed", "Require verified commit signatures")
	flagreg.Bool(f, "require-linear-history", "Forbid merge commits")
	flagreg.StringSlice(f, "bypass", "User or org/team allowed to bypass (repeatable)")
	_ = repoProtectAddCmd.MarkFlagRequired("pattern")
}
