package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// eventsCmd tails the Event stream.
var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Tail the Event stream (needs a token with the events:read scope)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		slug, _ := f.GetString("repo")
		types, _ := f.GetString("types")
		asJSON, _ := f.GetBool("json")
		return client.TailEvents(cmd.Context(), host, slug, types, asJSON, cmd.OutOrStdout())
	},
}

func init() {
	rootCmd.AddCommand(eventsCmd)
	f := eventsCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "types", "Comma-separated Event types; a trailing * matches a prefix, e.g. run.*")
	flagreg.Bool(f, "json", "JSON output")
}
