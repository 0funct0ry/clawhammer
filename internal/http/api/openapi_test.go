package api

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const goldenPath = "testdata/openapi.golden.json"

func TestOpenAPIGolden(t *testing.T) {
	b, err := json.MarshalIndent(OpenAPI(APIVersion), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(goldenPath, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil || string(want) != string(b) {
		t.Fatal("the OpenAPI document differs from " + goldenPath + "; run `make openapi` and commit the result")
	}
}

func TestOpenAPIRegistryWellFormed(t *testing.T) {
	seen := map[string]bool{}
	rows := map[string]bool{}
	for _, o := range ops {
		k := o.Method + " " + o.Path
		if seen[k] {
			t.Errorf("duplicate registry row %s", k)
		}
		seen[k], rows[k] = true, true
		if !strings.HasPrefix(o.Path, "/") || o.Summary == "" || o.Tag == "" {
			t.Errorf("%s: incomplete row", k)
		}
	}
	for k := range typed {
		if !rows[k] {
			t.Errorf("typed entry %q has no registry row", k)
		}
	}
	doc := OpenAPI(APIVersion)
	if doc["openapi"] != "3.1.0" {
		t.Fatal("version")
	}
	paths := doc["paths"].(map[string]any)
	if paths["/events"] == nil || paths["/repos/{owner}/{name}/webhooks"] == nil || paths["/user/notifications"] == nil {
		t.Fatal("M16 endpoints missing from the document")
	}
	for p := range paths {
		if strings.HasPrefix(p, "/runner/") {
			t.Errorf("internal route %s must not be published", p)
		}
	}
	// the secret is write-only: it appears in the request schema, never in a response schema
	comps := doc["components"].(map[string]any)["schemas"].(map[string]any)
	if _, ok := comps["WebhookDoc"].(map[string]any)["properties"].(map[string]any)["secret"]; ok {
		t.Fatal("WebhookDoc must not carry a secret")
	}
}
