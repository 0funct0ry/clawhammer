package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// notificationCountCmd prints the unread count.
var notificationCountCmd = &cobra.Command{
	Use:   "count",
	Short: "Print the number of unread notifications",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		return client.NotificationCount(cmd.Context(), host, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	notificationCmd.AddCommand(notificationCountCmd)
	f := notificationCountCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
