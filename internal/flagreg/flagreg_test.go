package flagreg

import (
	"os"
	"testing"

	"github.com/spf13/pflag"
)

func TestRegistrySeeded(t *testing.T) {
	if len(rows) < 95 {
		t.Fatalf("registry has %d rows, want the full §18.2 table", len(rows))
	}
	for _, r := range rows {
		if len(r.Short) != 1 {
			t.Errorf("%s: short %q must be one letter", r.Long, r.Short)
		}
	}
}

func TestHelpersUseRegistry(t *testing.T) {
	fs := pflag.NewFlagSet("x", pflag.ContinueOnError)
	String(fs, "listen", "addr")
	if fs.Lookup("listen").Shorthand != "l" {
		t.Fatal("listen should be -l")
	}
}

func TestUnregisteredPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	Bool(pflag.NewFlagSet("x", pflag.ContinueOnError), "no-such-flag", "x")
}

// TestDocsUpToDate regenerates docs/reference/cli-flags.md and fails on drift.
func TestDocsUpToDate(t *testing.T) {
	const path = "../../docs/src/content/docs/reference/cli-flags.md"
	want := Markdown()
	got, _ := os.ReadFile(path)
	if string(got) != want {
		if os.Getenv("UPDATE_DOCS") == "" {
			t.Fatalf("%s is stale; run UPDATE_DOCS=1 go test ./internal/flagreg", path)
		}
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
