package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// authStatusCmd shows who the saved token belongs to.
var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the logged-in user for a server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		host, _ := cmd.Flags().GetString("host")
		return client.Status(cmd.Context(), host, cmd.OutOrStdout())
	},
}

func init() {
	authCmd.AddCommand(authStatusCmd)
	flagreg.String(authStatusCmd.Flags(), "host", "clawhammer server to talk to")
}
