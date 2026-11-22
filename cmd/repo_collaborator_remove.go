package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoCollaboratorRemoveCmd revokes a User's direct access to a Repository.
var repoCollaboratorRemoveCmd = &cobra.Command{
	Use:   "remove <owner>/<repo> <user>",
	Short: "Revoke a User's direct access",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.CollaboratorRemove(cmd.Context(), host, args[0], args[1], cmd.OutOrStdout())
	},
}

func init() {
	repoCollaboratorCmd.AddCommand(repoCollaboratorRemoveCmd)
	flagreg.String(repoCollaboratorRemoveCmd.Flags(), "host", "clawhammer server to talk to")
}
