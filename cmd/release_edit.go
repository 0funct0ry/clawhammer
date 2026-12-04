package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// releaseEditCmd changes a Release; --draft=false publishes it.
var releaseEditCmd = &cobra.Command{
	Use:   "edit <tag>",
	Short: "Edit a Release (--draft=false publishes it)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		o := client.ReleaseEditOpts{Tag: args[0]}
		host, _ := f.GetString("host")
		o.Repo, _ = f.GetString("repo")
		str := func(name string) *string {
			if !f.Changed(name) {
				return nil
			}
			v, _ := f.GetString(name)
			return &v
		}
		flag := func(name string) *bool {
			if !f.Changed(name) {
				return nil
			}
			v, _ := f.GetBool(name)
			return &v
		}
		o.Target, o.Title, o.Notes = str("target"), str("title"), str("notes")
		o.Draft, o.Prerelease, o.Latest = flag("draft"), flag("prerelease"), flag("latest")
		o.Generate, _ = f.GetBool("generate-notes")
		if file, _ := f.GetString("notes-file"); file != "" {
			if o.Notes != nil {
				return fmt.Errorf("--notes and --notes-file are mutually exclusive")
			}
			b, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			s := string(b)
			o.Notes = &s
		}
		return releaseExit(cmd, client.ReleaseEdit(cmd.Context(), host, o, cmd.OutOrStdout()))
	},
}

func init() {
	releaseCmd.AddCommand(releaseEditCmd)
	f := releaseEditCmd.Flags()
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
	_ = releaseEditCmd.MarkFlagRequired("repo")
}
