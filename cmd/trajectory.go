package cmd

import "github.com/spf13/cobra"

// trajectoryCmd groups the Trajectory commands. They exist only when agent features are enabled on the server.
var trajectoryCmd = &cobra.Command{
	Use:   "trajectory",
	Short: "Upload Agent Trajectories",
}

func init() { rootCmd.AddCommand(trajectoryCmd) }
