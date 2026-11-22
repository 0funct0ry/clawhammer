package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// authLogoutCmd forgets the saved token for a server.
var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove the saved token for a server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.Logout(host, cmd.OutOrStdout())
	},
}

func init() {
	authCmd.AddCommand(authLogoutCmd)
	flagreg.String(authLogoutCmd.Flags(), "host", "clawhammer server to talk to")
}
