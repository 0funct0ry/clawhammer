package cmd

import (
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

// mcpCmd runs the stdio bridge to the server's embedded MCP endpoint.
var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Serve MCP over stdio by relaying to the server (for Claude Code, Codex, Cursor)",
	Long: "Reads MCP messages on stdin and relays them to the server's /mcp endpoint with the stored token.\n" +
		"Credentials come from `clawhammer auth login`; CLAWHAMMER_HOST and CLAWHAMMER_TOKEN override them.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		host, _ := f.GetString("host")
		ts, _ := f.GetString("toolsets")
		ro, _ := f.GetBool("read-only")
		var sets []string
		for _, s := range strings.Split(ts, ",") {
			if s = strings.TrimSpace(s); s != "" {
				sets = append(sets, s)
			}
		}
		return client.RunMCPBridge(cmd.Context(), host, sets, ro, os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

func init() {
	rootCmd.AddCommand(mcpCmd)
	f := mcpCmd.Flags()
	flagreg.String(f, "host", "clawhammer server to talk to")
	flagreg.String(f, "toolsets", "Comma-separated tool groups to expose (identity, repos, issues, pulls, cicd, releases)")
	flagreg.Bool(f, "read-only", "Hide every tool that changes anything")
}
