package cmd

import "github.com/spf13/cobra"

// repoMirrorCmd groups pull and push Mirror commands.
var repoMirrorCmd = &cobra.Command{
	Use:   "mirror",
	Short: "Manage pull and push Mirrors of a Repository",
}

func init() { repoCmd.AddCommand(repoMirrorCmd) }
