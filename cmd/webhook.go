package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// webhookCmd groups Webhook commands.
var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "Manage Repository and Organization Webhooks",
}

func init() { rootCmd.AddCommand(webhookCmd) }

// hookScopeFlags registers --host, --repo and --org.
func hookScopeFlags(f *pflag.FlagSet) {
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "org", "Organization")
}

// hookOutFlags registers --json and --jq.
func hookOutFlags(f *pflag.FlagSet) {
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression ("+output.JQSubset+")")
}

func hookScope(f *pflag.FlagSet) (host string, sc client.HookScope, o output.Options) {
	host, _ = f.GetString("host")
	sc.Repo, _ = f.GetString("repo")
	sc.Org, _ = f.GetString("org")
	if f.Lookup("json") != nil {
		o.JSON, _ = f.GetBool("json")
		o.JQ, _ = f.GetString("jq")
	}
	return
}

// hookEditFlags registers the flags shared by create and edit.
func hookEditFlags(f *pflag.FlagSet) {
	flagreg.String(f, "name", "Name")
	flagreg.String(f, "url", "URL (public base URL, or server URL)")
	flagreg.String(f, "hook-format", "Webhook format: json, slack, discord or mattermost")
	flagreg.String(f, "content-type", "Webhook content type: json or form")
	flagreg.String(f, "events", "Comma-separated Event types a Webhook receives (default *)")
	flagreg.String(f, "branch-filter", "Branch globs a Webhook applies to (comma-separated)")
	flagreg.String(f, "secret-file", "Read the Webhook signing secret from a file")
	flagreg.Bool(f, "secret-stdin", "Read the Webhook signing secret from stdin")
}

func split(s string) []string {
	var out []string
	for _, p := range splitComma(s) {
		out = append(out, p)
	}
	return out
}

func splitComma(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		if r != ' ' {
			cur += string(r)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// hookInput builds the request from the flags that were given.
func hookInput(cmd *cobra.Command) (client.HookInput, error) {
	f := cmd.Flags()
	var in client.HookInput
	str := func(flag string, dst **string) {
		if f.Changed(flag) {
			v, _ := f.GetString(flag)
			*dst = &v
		}
	}
	str("name", &in.Name)
	str("url", &in.URL)
	str("hook-format", &in.Format)
	str("content-type", &in.ContentType)
	if f.Changed("events") {
		v, _ := f.GetString("events")
		l := split(v)
		in.Events = &l
	}
	if f.Changed("branch-filter") {
		v, _ := f.GetString("branch-filter")
		l := split(v)
		in.BranchFilter = &l
	}
	file, _ := f.GetString("secret-file")
	stdin, _ := f.GetBool("secret-stdin")
	if file != "" || stdin {
		sec, err := client.ReadSecret(file, cmd.InOrStdin())
		if err != nil {
			return in, err
		}
		in.Secret = &sec
	}
	return in, nil
}
