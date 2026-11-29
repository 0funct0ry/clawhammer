package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// runCmd groups Run commands.
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "List, inspect, start, cancel and re-run Runs",
}

func init() { rootCmd.AddCommand(runCmd) }

// runNumber parses the Run number argument ("318" or "#318").
func runNumber(arg string) (int, error) {
	if len(arg) > 0 && arg[0] == '#' {
		arg = arg[1:]
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%q is not a Run number", arg)
	}
	return n, nil
}
