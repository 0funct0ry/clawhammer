package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// varDeleteCmd: Delete a Variable.
var varDeleteCmd = &cobra.Command{
	Use:   "delete NAME",
	Short: "Delete a Variable",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		owner, _ := f.GetString("owner")
		return client.VarDelete(cmd.Context(), host, client.CIScope{Repo: repo, Owner: owner}, args[0], cmd.OutOrStdout())
	},
}

func init() {
	varCmd.AddCommand(varDeleteCmd)
	f := varDeleteCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
}
