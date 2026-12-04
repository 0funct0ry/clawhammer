package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoMirrorAddCmd adds a pull or push Mirror. An ssh:// push Mirror prints the public key to
// install on the remote.
var repoMirrorAddCmd = &cobra.Command{
	Use:   "add <remote-url>",
	Short: "Add a pull or push Mirror",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		in := client.MirrorInput{URL: args[0]}
		in.Direction, _ = f.GetString("direction")
		in.Provider, _ = f.GetString("from")
		in.Username, _ = f.GetString("username")
		in.Token, _ = f.GetString("token")
		in.Confirm, _ = f.GetBool("yes")
		if in.Direction == "push" && !in.Confirm {
			return errors.New("a push Mirror writes to the remote and may delete refs there: confirm with --yes")
		}
		if f.Changed("interval") {
			d, _ := f.GetDuration("interval")
			in.Interval = &d
		}
		if f.Changed("sync-on-push") {
			v, _ := f.GetBool("sync-on-push")
			in.SyncOnPush = &v
		}
		if f.Changed("prune") {
			v, _ := f.GetBool("prune")
			in.Prune = &v
		}
		return client.MirrorAdd(cmd.Context(), host, repo, in, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	repoMirrorCmd.AddCommand(repoMirrorAddCmd)
	f := repoMirrorAddCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.StringDefault(f, "direction", "pull", "Mirror direction: pull or push")
	flagreg.StringDefault(f, "from", "git", "Migration source (github, gitea, forgejo) or the ref a branch starts from")
	flagreg.String(f, "username", "User name (or the username for a remote)")
	flagreg.String(f, "token", "Token")
	flagreg.Duration(f, "interval", 0, "Sync interval, for example 8h (0 = manual)")
	flagreg.Bool(f, "prune", "Delete remote refs the Repository no longer has")
	flagreg.Bool(f, "sync-on-push", "Sync push Mirrors shortly after every push")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
	_ = repoMirrorAddCmd.MarkFlagRequired("repo")
}
