package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// notificationDoneCmd marks notifications as done.
var notificationDoneCmd = &cobra.Command{
	Use:   "done [<id>]",
	Short: "Mark a notification (or all, with --all) as done",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		all, _ := f.GetBool("all")
		repo, _ := f.GetString("repo")
		if all == (len(args) == 1) {
			return errors.New("give a notification id, or --all")
		}
		id := ""
		if len(args) == 1 {
			id = args[0]
		}
		return client.NotificationMark(cmd.Context(), host, id, all, repo, "done", cmd.OutOrStdout())
	},
}

func init() {
	notificationCmd.AddCommand(notificationDoneCmd)
	f := notificationDoneCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.Bool(f, "all", "Apply to every matching notification")
	flagreg.String(f, "repo", "Repository, owner/name")
}
