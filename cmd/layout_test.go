package cmd

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// commandFiles maps every non-root command to its required file name.
func commandFiles(root *cobra.Command) map[string]string {
	m := map[string]string{}
	var walk func(c *cobra.Command, path []string)
	walk = func(c *cobra.Command, path []string) {
		for _, ch := range c.Commands() {
			p := append(append([]string{}, path...), ch.Name())
			m[strings.Join(p, "_")+".go"] = strings.Join(p, " ")
			walk(ch, p)
		}
	}
	walk(root, nil)
	return m
}

func countCommandLiterals(t *testing.T, file string) int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	ast.Inspect(f, func(x ast.Node) bool {
		if cl, ok := x.(*ast.CompositeLit); ok {
			if s, ok := cl.Type.(*ast.SelectorExpr); ok && s.Sel.Name == "Command" {
				n++
			}
		}
		return true
	})
	return n
}

// checkLayout returns every violation of SPEC §3.2 for the given command tree and cmd/ directory.
func checkLayout(t *testing.T, root *cobra.Command, dir string) []string {
	t.Helper()
	var bad []string
	want := commandFiles(root)
	entries, _ := os.ReadDir(dir)
	have := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			bad = append(bad, "unexpected directory cmd/"+name)
			continue
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		have[name] = true
		b, _ := os.ReadFile(filepath.Join(dir, name))
		if lines := strings.Count(string(b), "\n"); lines > 200 {
			bad = append(bad, name+": exceeds 200 lines")
		}
		if name == "root.go" {
			continue
		}
		if _, ok := want[name]; !ok {
			bad = append(bad, name+": file has no matching command")
		}
		if n := countCommandLiterals(t, filepath.Join(dir, name)); n != 1 {
			bad = append(bad, name+": must declare exactly one cobra.Command")
		}
	}
	for f, c := range want {
		if !have[f] {
			bad = append(bad, "command \""+c+"\" has no file cmd/"+f)
		}
	}
	sort.Strings(bad)
	return bad
}

func TestCmdLayout(t *testing.T) {
	if bad := checkLayout(t, rootCmd, "."); len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
}

func TestCmdLayoutDetectsViolations(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "stray.go"), []byte("package cmd\n"), 0o644)
	root := &cobra.Command{Use: "x"}
	root.AddCommand(&cobra.Command{Use: "repo"})
	bad := strings.Join(checkLayout(t, root, dir), "\n")
	if !strings.Contains(bad, "stray.go") || !strings.Contains(bad, "repo.go") {
		t.Fatalf("expected violations, got %q", bad)
	}
}

func TestMainShape(t *testing.T) {
	b, err := os.ReadFile("../main.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, "func ") != 1 || !strings.Contains(s, "cmd.Execute()") {
		t.Fatal("main.go must only call cmd.Execute()")
	}
}
