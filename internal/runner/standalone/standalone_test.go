package standalone

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// The file `register` writes must not contain empty optional keys: the commented examples below it
// are meant to be uncommented, and a second definition of a key is a TOML error.
func TestWrittenConfigHasNoEmptyOptionalKeysAndCanBeEdited(t *testing.T) {
	b, err := toml.Marshal(Config{URL: "http://x", RunnerToken: "cwr_t", ID: "1", Name: "box", Labels: []string{"gpu"}})
	if err != nil {
		t.Fatal(err)
	}
	text := header + string(b) + optional
	for _, key := range []string{"executor", "docker_host", "allow_shell", "concurrency", "work_dir"} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, key+" ") || strings.HasPrefix(line, key+"=") {
				t.Fatalf("key %q must only appear commented out: %q", key, line)
			}
		}
	}
	edited := strings.NewReplacer(`# executor    = "docker"`, `executor = "shell"`, "# allow_shell = false", "allow_shell = true", "# concurrency = 1", "concurrency = 3").Replace(text)
	path := filepath.Join(t.TempDir(), "runner.toml")
	if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal("an edited file must load:", err)
	}
	if c.Executor != "shell" || !c.AllowShell || c.Concurrency != 3 || len(c.Labels) != 1 || c.RunnerToken != "cwr_t" {
		t.Fatalf("%+v", c)
	}
}

func TestMergeLabelsDeduplicatesInOrder(t *testing.T) {
	got := MergeLabels([]string{"linux", "arm64"}, []string{"gpu", "linux"}, []string{" ", "x"})
	if strings.Join(got, ",") != "linux,arm64,gpu,x" {
		t.Fatal(got)
	}
}

func TestBackoffGrowsAndIsCapped(t *testing.T) {
	prev := 0.0
	for i := 0; i < 10; i++ {
		d := Backoff(i).Seconds()
		if d < 1 || d > 75 {
			t.Fatalf("attempt %d: %v", i, d)
		}
		if i == 0 && d > 1.3 {
			t.Fatalf("first retry is about 1 s: %v", d)
		}
		prev = d
	}
	if prev < 60 {
		t.Fatalf("the delay must reach the 60 s cap: %v", prev)
	}
}
