package cmd

import (
	"bufio"
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// authLoginCmd verifies a Personal Access Token and saves it in hosts.toml.
var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Save a Personal Access Token for a server",
	Long:  "Verifies the token against the server and stores it in ~/.config/clawhammer/hosts.toml.\nWithout --token, the token is read from stdin: echo $TOKEN | clawhammer auth login -H localhost:7420",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		tok, _ := f.GetString("token")
		if tok == "" {
			line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
			if err != nil && line == "" {
				return errors.New("no token: pass --token or pipe it on stdin")
			}
			tok = line
		}
		return client.Login(cmd.Context(), host, tok, cmd.OutOrStdout())
	},
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	f := authLoginCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "token", "Token")
}
