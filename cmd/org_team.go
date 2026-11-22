package cmd

import "github.com/spf13/cobra"

// orgTeamCmd groups Team commands.
var orgTeamCmd = &cobra.Command{
	Use:   "team",
	Short: "Manage Teams",
}

func init() { orgCmd.AddCommand(orgTeamCmd) }
