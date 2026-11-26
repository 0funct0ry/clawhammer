package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// adminUserCreateCmd creates a User from the command line.
var adminUserCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a User (password read from stdin)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		username, _ := f.GetString("username")
		email, _ := f.GetString("email")
		admin, _ := f.GetBool("admin")
		pw, err := app.ReadPasswordLine(cmd.InOrStdin())
		if err != nil {
			return err
		}
		return app.WithStore(cmd.Context(), cfgFile, f, true, func(cfg *config.Config, st *store.Store) error {
			return app.CreateUser(cmd.Context(), cfg, st, username, email, pw, admin, cmd.OutOrStdout())
		})
	},
}

func init() {
	adminUserCmd.AddCommand(adminUserCreateCmd)
	f := adminUserCreateCmd.Flags()
	flagreg.String(f, "username", "User name")
	flagreg.String(f, "email", "Email address")
	flagreg.Bool(f, "password-stdin", "Read password from stdin")
	flagreg.Bool(f, "admin", "Make the User a site admin")
	flagreg.String(f, "data-dir", config.DataDirHelp())
	flagreg.String(f, "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
	_ = adminUserCreateCmd.MarkFlagRequired("username")
	_ = adminUserCreateCmd.MarkFlagRequired("email")
	_ = adminUserCreateCmd.MarkFlagRequired("password-stdin")
}
