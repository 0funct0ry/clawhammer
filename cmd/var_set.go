package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// varSetCmd: Create or overwrite a Variable.
var varSetCmd = &cobra.Command{
	Use:   "set NAME",
	Short: "Create or overwrite a Variable",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		owner, _ := f.GetString("owner")
		val, _ := f.GetString("value")
		return client.VarSet(cmd.Context(), host, client.CIScope{Repo: repo, Owner: owner}, args[0], val, cmd.OutOrStdout())
	},
}

func init() {
	varCmd.AddCommand(varSetCmd)
	f := varSetCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.String(f, "value", "Value")
	_ = varSetCmd.MarkFlagRequired("value")
}
