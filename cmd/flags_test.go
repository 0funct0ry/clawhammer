package cmd

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/0funct0ry/clawhammer/internal/flagreg"
)

var reservedLetters = map[string]string{
	"c": "config", "V": "verbose", "H": "host", "j": "json", "q": "jq",
	"o": "owner", "R": "repo", "h": "help", "v": "version",
}

func allCommands(c *cobra.Command) []*cobra.Command {
	out := []*cobra.Command{c}
	for _, ch := range c.Commands() {
		out = append(out, allCommands(ch)...)
	}
	return out
}

// checkFlags returns every violation of SPEC §18.1 for the tree.
func checkFlags(root *cobra.Command) []string {
	var bad []string
	seen := map[string]string{} // long -> short
	for _, c := range allCommands(root) {
		c.InitDefaultHelpFlag()
		if c == root {
			c.InitDefaultVersionFlag()
		}
		used := map[string]string{}
		visit := func(f *pflag.Flag) {
			where := c.CommandPath() + " --" + f.Name
			if f.Shorthand == "" {
				bad = append(bad, where+": missing short form")
				return
			}
			if prev, ok := seen[f.Name]; ok && prev != f.Shorthand {
				bad = append(bad, where+": long name has two letters")
			}
			seen[f.Name] = f.Shorthand
			if other, ok := used[f.Shorthand]; ok && other != f.Name {
				bad = append(bad, fmt.Sprintf("%s: letter -%s also used by --%s", where, f.Shorthand, other))
			}
			used[f.Shorthand] = f.Name
			if want, ok := reservedLetters[f.Shorthand]; ok && want != f.Name {
				bad = append(bad, where+": reserved letter -"+f.Shorthand)
			}
			if f.Name != "help" && f.Name != "version" && flagreg.Short(f.Name) != f.Shorthand {
				bad = append(bad, where+": letter differs from registry")
			}
		}
		c.LocalFlags().VisitAll(visit)
		c.InheritedFlags().VisitAll(visit)
		var buf bytes.Buffer
		c.SetOut(&buf)
		_ = c.Help()
		c.Flags().VisitAll(func(f *pflag.Flag) {
			if f.Shorthand != "" && !strings.Contains(buf.String(), "-"+f.Shorthand+", --"+f.Name) {
				bad = append(bad, c.CommandPath()+": help does not show -"+f.Shorthand+", --"+f.Name)
			}
		})
	}
	return bad
}

func TestFlags(t *testing.T) {
	if bad := checkFlags(rootCmd); len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
}

func TestFlagsDetectsViolations(t *testing.T) {
	root := &cobra.Command{Use: "x"}
	sub := &cobra.Command{Use: "y"}
	sub.Flags().String("nodash", "", "no short form")
	sub.Flags().StringP("listen", "z", "", "wrong letter")
	root.AddCommand(sub)
	if len(checkFlags(root)) < 2 {
		t.Fatal("expected violations")
	}
}

func TestUnregisteredFlagPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for unregistered long name")
		}
	}()
	flagreg.Bool((&cobra.Command{}).Flags(), "not-in-registry", "x")
}
