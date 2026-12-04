package cmd

import (
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoMigrateCmd imports a Repository (and optionally its Issues, Pull Requests and Releases) from
// GitHub, Gitea, Forgejo or a plain Git URL.
var repoMigrateCmd = &cobra.Command{
	Use:   "migrate <source-url>",
	Short: "Import a Repository from GitHub, Gitea, Forgejo or plain Git",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		o := output.Options{JSON: asJSON, JQ: jq}
		in := client.MigrateInput{URL: args[0]}
		in.Provider, _ = f.GetString("from")
		in.Token, _ = f.GetString("token")
		in.Username, _ = f.GetString("username")
		in.Owner, _ = f.GetString("owner")
		in.Name, _ = f.GetString("name")
		in.Description, _ = f.GetString("description")
		in.Private, _ = f.GetBool("private")
		in.Items, _ = f.GetStringSlice("items")
		in.Mirror, _ = f.GetBool("mirror")
		in.Interval, _ = f.GetDuration("interval")
		maps, _ := f.GetStringSlice("map")
		if len(maps) > 0 {
			in.Authors = map[string]string{}
			for _, m := range maps {
				k, v, ok := strings.Cut(m, "=")
				if !ok || k == "" || v == "" {
					return errors.New("--map must be remote=local, got " + m)
				}
				in.Authors[k] = v
			}
		}
		if p, _ := f.GetBool("preview"); p {
			return client.MigratePreview(cmd.Context(), host, in, cmd.OutOrStdout(), o)
		}
		if yes, _ := f.GetBool("yes"); !yes {
			return errors.New("migrating creates a Repository and imports from a remote server: review with --preview, then confirm with --yes")
		}
		wait, _ := f.GetBool("wait")
		return client.Migrate(cmd.Context(), host, in, wait, cmd.OutOrStdout(), o)
	},
}

func init() {
	repoCmd.AddCommand(repoMigrateCmd)
	f := repoMigrateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
	flagreg.StringDefault(f, "from", "git", "Migration source (github, gitea, forgejo) or the ref a branch starts from")
	flagreg.String(f, "token", "Token")
	flagreg.String(f, "username", "User name (or the username for a remote)")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.String(f, "name", "Name")
	flagreg.String(f, "description", "Description")
	flagreg.Bool(f, "private", "Private visibility")
	flagreg.StringSlice(f, "items", "What to import (comma-separated: labels, milestones, issues, pulls, comments, reviews, releases)")
	flagreg.StringSlice(f, "map", "Map a remote login to a local user, remote=local (repeatable)")
	flagreg.Bool(f, "mirror", "Keep the Repository as a pull Mirror after the import")
	flagreg.Duration(f, "interval", 0, "Sync interval, for example 8h (0 = manual)")
	flagreg.Bool(f, "preview", "Show what would be imported without importing")
	flagreg.Bool(f, "wait", "Wait for completion")
	flagreg.Bool(f, "yes", "Assume yes to confirmations")
}
