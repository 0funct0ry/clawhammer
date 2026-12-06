package cmd

import "github.com/spf13/cobra"

// leaseCmd groups the Lease commands. They exist only when agent features are enabled on the server.
var leaseCmd = &cobra.Command{
	Use:   "lease",
	Short: "Claim, renew, release and list Leases on Issues, branches and paths",
}

func init() { rootCmd.AddCommand(leaseCmd) }
