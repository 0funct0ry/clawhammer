package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// repoCreateCmd creates a Repository in your personal account.
var repoCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a Repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		owner, _ := f.GetString("owner")
		desc, _ := f.GetString("description")
		private, _ := f.GetBool("private")
		public, _ := f.GetBool("public")
		internal, _ := f.GetBool("internal")
		readme, _ := f.GetBool("readme")
		gi, _ := f.GetString("gitignore")
		lic, _ := f.GetString("license")
		asJSON, _ := f.GetBool("json")
		jq, _ := f.GetString("jq")
		vis := "private"
		switch {
		case private && public, internal && (private || public):
			return errors.New("choose only one of --private, --public, --internal")
		case public:
			vis = "public"
		case internal:
			vis = "internal"
		}
		return client.RepoCreate(cmd.Context(), host, client.RepoCreateParams{Owner: owner, Name: args[0], Description: desc,
			Visibility: vis, Readme: readme, Gitignore: gi, License: lic}, cmd.OutOrStdout(), output.Options{JSON: asJSON, JQ: jq})
	},
}

func init() {
	repoCmd.AddCommand(repoCreateCmd)
	f := repoCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "owner", "Owner (user or Organization) scope")
	flagreg.String(f, "description", "Description")
	flagreg.Bool(f, "private", "Private visibility")
	flagreg.Bool(f, "public", "Public visibility")
	flagreg.Bool(f, "internal", "Internal visibility")
	flagreg.Bool(f, "readme", "Initialise with a README")
	flagreg.String(f, "gitignore", ".gitignore template")
	flagreg.String(f, "license", "License")
	flagreg.Bool(f, "json", "JSON output")
	flagreg.String(f, "jq", "Filter JSON output with a jq expression")
}
