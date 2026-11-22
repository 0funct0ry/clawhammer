package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// repoCollaboratorAddCmd grants a User a role on a Repository.
var repoCollaboratorAddCmd = &cobra.Command{
	Use:   "add <owner>/<repo> <user>",
	Short: "Grant a User access to a Repository",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		role, _ := f.GetString("role")
		return client.CollaboratorSet(cmd.Context(), host, args[0], args[1], role, cmd.OutOrStdout())
	},
}

func init() {
	repoCollaboratorCmd.AddCommand(repoCollaboratorAddCmd)
	f := repoCollaboratorAddCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "role", "Role: read, write or admin")
}
