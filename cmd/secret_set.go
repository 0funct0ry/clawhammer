package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// secretSetCmd: Create or overwrite a Secret; the value comes from --file or stdin, never argv.
var secretSetCmd = &cobra.Command{
	Use:   "set NAME",
	Short: "Create or overwrite a Secret (value from --file or stdin)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		repo, _ := f.GetString("repo")
		owner, _ := f.GetString("owner")
		file, _ := f.GetString("file")
		v, err := client.ReadSecretValue(file, cmd.InOrStdin())
		if err != nil {
			return err
		}
		return client.SecretSet(cmd.Context(), host, client.CIScope{Repo: repo, Owner: owner}, args[0], v, cmd.OutOrStdout())
	},
}

func init() {
	secretCmd.AddCommand(secretSetCmd)
	f := secretSetCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.String(f, "file", "Read from a file")
}
