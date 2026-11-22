package cmd

import "github.com/spf13/cobra"

// orgMemberCmd groups Organization member commands.
var orgMemberCmd = &cobra.Command{
	Use:   "member",
	Short: "Manage Organization members",
}

func init() { orgCmd.AddCommand(orgMemberCmd) }
