package schema_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/pipeline/schema"
	"github.com/0funct0ry/clawhammer/internal/pipeline/schemagen"
)

// The embedded schema must equal a fresh generation (run `make schema`).
func TestEmbeddedSchemaIsFresh(t *testing.T) {
	fresh, err := schemagen.Generate("../model")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(fresh, schema.JSON) {
		t.Fatal("embedded schema is stale: run `make schema`")
	}
	var m map[string]any
	if err := json.Unmarshal(schema.JSON, &m); err != nil {
		t.Fatal(err)
	}
	if m["$id"] != schemagen.ID {
		t.Fatalf("$id = %v", m["$id"])
	}
}

// The syntax reference page is generated from the model; run
// `UPDATE_DOCS=1 go test ./internal/pipeline/schema` after changing the model.
func TestSyntaxReferenceIsFresh(t *testing.T) {
	want, err := schemagen.Reference("../model")
	if err != nil {
		t.Fatal(err)
	}
	const path = "../../../docs/src/content/docs/pipelines/syntax-reference.md"
	if os.Getenv("UPDATE_DOCS") != "" {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatal("syntax-reference.md is stale: run UPDATE_DOCS=1 go test ./internal/pipeline/schema")
	}
}
