package cmd

import (
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestListViewCommandsHaveJSONAndJQ walks the cobra tree: every list, view and get command (anywhere) must register
// --json/-j and --jq/-q with the registered letters (M16 D12). Fix the command; do not exempt it.
func TestListViewCommandsHaveJSONAndJQ(t *testing.T) {
	var bad []string
	for _, c := range allCommands(rootCmd) {
		switch c.Name() {
		case "list", "view", "get":
		default:
			continue
		}
		c.InitDefaultHelpFlag()
		for long, short := range map[string]string{"json": "j", "jq": "q"} {
			f := c.Flags().Lookup(long)
			if f == nil {
				bad = append(bad, c.CommandPath()+": missing --"+long)
			} else if f.Shorthand != short {
				bad = append(bad, c.CommandPath()+": --"+long+" must be -"+short)
			}
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Fatalf("list/view/get commands without --json/--jq:\n%s", strings.Join(bad, "\n"))
	}
}

var _ = cobra.Command{}
