package pipeline

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Every function outside the engine that moves refs must tell the Pipeline
// service (directly or through PushAccepted). The check is static, in the
// style of M11's archive-route enumeration test.
func TestEveryRefMoverNotifiesPipelines(t *testing.T) {
	movers := map[string]bool{"UpdateRef": true, "ForceRef": true, "Seed": true, "Fork": true, "ServeReceivePack": true, "ReceivePack": true}
	notify := map[string]bool{"PushAccepted": true, "PipelineRefsMoved": true, "PipelineReindex": true, "moved": true}
	// Functions that only delete refs (nothing to validate) or roll back inside the same operation.
	allow := map[string]string{
		"internal/service/branch/branch.go:Delete":        "deletes a branch; nothing to validate",
		"internal/service/pull/merge.go:deleteHead":       "deletes the merged head branch",
		"internal/service/pull/background.go:RefsMoved":   "only moves refs/pull/N/head bookkeeping refs, which hold no new content",
		"internal/service/release/release.go:publishInTx": "moves the tag inside the publish transaction; every caller runs afterPublish (PushAccepted) after commit",
		"internal/service/pull/pull.go:Create":            "only creates the refs/pull/N/head bookkeeping ref",
	}
	root := "../../.."
	var offenders []string
	fset := token.NewFileSet()
	_ = filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if strings.HasPrefix(rel, "internal/gitengine/") || strings.HasPrefix(rel, "internal/pipeline/") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			moves, notifies := false, false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					name := ""
					switch x := c.Fun.(type) {
					case *ast.SelectorExpr:
						name = x.Sel.Name
					case *ast.Ident:
						name = x.Name
					}
					if movers[name] {
						// only calls on an Engine value count: s.Engine.X(...), eng.X(...), s.Repos.Engine.X(...)
						if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
							if recv := exprString(sel.X); strings.Contains(strings.ToLower(recv), "engine") || recv == "eng" || recv == "e" {
								moves = true
							}
						}
					}
					if notify[name] {
						notifies = true
					}
					// a hook closure passed to the transport counts: After: func(...) { ...PushAccepted... }
				}
				return true
			})
			if moves && !notifies {
				key := rel + ":" + fn.Name.Name
				if _, ok := allow[key]; !ok {
					offenders = append(offenders, key)
				}
			}
		}
		return nil
	})
	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Fatalf("these functions move refs without notifying the Pipeline service:\n  %s", strings.Join(offenders, "\n  "))
	}
}

func exprString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprString(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		return exprString(x.Fun) + "()"
	}
	return ""
}
