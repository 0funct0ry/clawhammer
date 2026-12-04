package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// releaseCreateCmd creates a Release; files are uploaded to a draft that is then published.
var releaseCreateCmd = &cobra.Command{
	Use:   "create <tag> [<file>...]",
	Short: "Create a Release (a new tag is created on publish)",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		o := client.ReleaseCreateOpts{Tag: args[0], Files: args[1:]}
		host, _ := f.GetString("host")
		o.Repo, _ = f.GetString("repo")
		o.Target, _ = f.GetString("target")
		o.Title, _ = f.GetString("title")
		o.Notes, _ = f.GetString("notes")
		o.Generate, _ = f.GetBool("generate-notes")
		o.Draft, _ = f.GetBool("draft")
		o.Prerelease, _ = f.GetBool("prerelease")
		o.Latest, _ = f.GetBool("latest")
		if file, _ := f.GetString("notes-file"); file != "" {
			if f.Changed("notes") {
				return fmt.Errorf("--notes and --notes-file are mutually exclusive")
			}
			b, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			o.Notes = string(b)
		}
		return releaseExit(cmd, client.ReleaseCreate(cmd.Context(), host, o, cmd.OutOrStdout(), cmd.ErrOrStderr()))
	},
}

func init() {
	releaseCmd.AddCommand(releaseCreateCmd)
	f := releaseCreateCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "repo", "Repository, owner/name")
	flagreg.String(f, "target", "Target ref")
	flagreg.String(f, "title", "Title")
	flagreg.String(f, "notes", "Release notes")
	flagreg.String(f, "notes-file", "Release notes from a file")
	flagreg.Bool(f, "generate-notes", "Generate notes from merged PRs")
	flagreg.Bool(f, "draft", "Draft")
	flagreg.Bool(f, "prerelease", "Mark as pre-release")
	flagreg.Bool(f, "latest", "Mark as Latest (pins it over the computed choice)")
	_ = releaseCreateCmd.MarkFlagRequired("repo")
}
