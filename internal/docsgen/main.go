// Command docsgen writes the reference pages that must not drift from the code: the REST API (from the OpenAPI
// registry), Events & Webhooks (from the event structs) and Error rule codes (from the source). `make docs-api`
// runs it; a test fails when the committed pages differ from a fresh generation (M16 D11).
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const outDir = "docs/src/content/docs/reference"

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	pages, err := Generate(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "docsgen:", err)
		os.Exit(1)
	}
	for name, body := range pages {
		p := filepath.Join(root, outDir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "docsgen:", err)
			os.Exit(1)
		}
	}
}
