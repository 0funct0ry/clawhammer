package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPagesUpToDate fails when a committed reference page differs from a fresh generation.
// UPDATE_DOCS=1 rewrites them (the same as `make docs-api`).
func TestPagesUpToDate(t *testing.T) {
	root := filepath.Join("..", "..")
	pages, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range pages {
		p := filepath.Join(root, outDir, name)
		if os.Getenv("UPDATE_DOCS") != "" {
			if err := os.WriteFile(p, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			t.Errorf("%s is stale; run `make docs-api`", name)
		}
	}
}

func TestErrorCatalogueContent(t *testing.T) {
	pages, err := Generate(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	e := pages["error-rule-codes.md"]
	for _, rule := range []string{"webhook.url.private", "idempotency.mismatch", "repo.not_found", "issue.stale", "events.replay_expired"} {
		if !strings.Contains(e, "`"+rule+"`") {
			t.Errorf("catalogue lacks %s", rule)
		}
	}
	if strings.Contains(e, "| `parse.") {
		t.Error("Pipeline codes belong on their own page")
	}
	if !strings.Contains(pages["events-webhooks.md"], "X-Hub-Signature-256") || !strings.Contains(pages["rest-api.md"], "/webhooks/{id}/tests") {
		t.Error("pages lack expected content")
	}
}
