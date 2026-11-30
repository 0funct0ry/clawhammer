package event

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var update = os.Getenv("UPDATE_GOLDEN") != ""

// samples holds one populated payload per struct; each has a golden JSON fixture in testdata/.
var samples = map[string]any{
	"push":    Push{Ref: "refs/heads/main", Kind: "branch", Before: "a", After: "b", Commits: []PushCommit{{SHA: "b", Subject: "fix", Author: "daniel"}}},
	"subject": Subject{Number: 7, Title: "Bug", State: "open"},
	"comment": Comment{Number: 7, CommentID: "c1"},
	"run":     RunData{Run: "r1", Number: 3, Stem: "ci", SHA: "b", Ref: "refs/heads/main", Conclusion: "success"},
	"repo":    RepoData{Repo: "acme/api"},
	"tag":     TagData{Tag: "v1", SHA: "b"},
	"ping":    Ping{Zen: "Keep it logically awesome.", WebhookID: "w1"},
	"envelope": Envelope{ID: "01H", Type: "push", Version: Version, At: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Owner: "acme", Repo: "acme/api", Actor: Actor{Slug: "scout", Kind: "agent", Sponsor: "daniel"},
		URL: "https://x/acme/api", Data: json.RawMessage(`{"ref":"refs/heads/main"}`)},
}

func TestGoldens(t *testing.T) {
	for name, v := range samples {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("testdata", name+".golden.json")
		if update {
			if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil || string(want) != string(b)+"\n" {
			t.Errorf("%s differs from golden (UPDATE_GOLDEN=1 to regenerate)", name)
		}
	}
}

func TestTruncate(t *testing.T) {
	big := json.RawMessage(`"` + string(make([]byte, MaxPayload)) + `"`)
	if string(Truncate(big)) != `{"truncated":true}` {
		t.Fatal("not truncated")
	}
}
