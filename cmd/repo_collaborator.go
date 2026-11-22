package cmd

import "github.com/spf13/cobra"

// repoCollaboratorCmd groups Repository collaborator commands.
var repoCollaboratorCmd = &cobra.Command{
	Use:   "collaborator",
	Short: "Manage direct access to a Repository",
}

func init() { repoCmd.AddCommand(repoCollaboratorCmd) }
