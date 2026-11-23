package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// prCmd groups Pull Request commands.
var prCmd = &cobra.Command{
	Use:   "pr",
	Short: "Create, review and merge Pull Requests",
}

func init() { rootCmd.AddCommand(prCmd) }

// prNumber parses "12" or "#12".
func prNumber(arg string) (int, error) {
	n, err := strconv.Atoi(strings.TrimPrefix(arg, "#"))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("Pull Request number must be a positive integer, got %q", arg)
	}
	return n, nil
}
