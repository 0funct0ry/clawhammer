package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// notificationListCmd lists notifications.
var notificationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notifications (unread by default)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		state, _ := f.GetString("state")
		reason, _ := f.GetString("reason")
		repo, _ := f.GetString("repo")
		limit, _ := f.GetInt("limit")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.NotificationList(cmd.Context(), host, state, reason, repo, limit, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	notificationCmd.AddCommand(notificationListCmd)
	f := notificationListCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "state", "Filter by state: unread, read, done or all")
	flagreg.String(f, "reason", "Close or lock reason, or notification reason")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.Int(f, "limit", 30, "Maximum results")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
