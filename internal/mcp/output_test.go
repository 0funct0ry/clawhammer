package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

type item struct {
	ID   int    `json:"id"`
	Body string `json:"body,omitempty"`
}

func TestRenderFieldsAndCaps(t *testing.T) {
	l := &List{Offset: 40}
	for i := 0; i < 50; i++ {
		l.Items = append(l.Items, item{ID: i, Body: strings.Repeat("x", 200)})
	}
	out, err := render(l, nil, 2000)
	if err != nil || len(out) > 2000 {
		t.Fatalf("len %d err %v", len(out), err)
	}
	var m List
	_ = json.Unmarshal([]byte(out), &m)
	off, err := DecodeCursor(m.NextCursor)
	if !m.Truncated || err != nil || off != 40+len(m.Items) {
		t.Fatalf("truncated=%v cursor=%q off=%d items=%d", m.Truncated, m.NextCursor, off, len(m.Items))
	}
	out, _ = render(l, []string{"id"}, 65536)
	if strings.Contains(out, "body") || strings.Contains(out, " ") {
		t.Fatalf("fields not applied / not compact: %.80s", out)
	}
	// single item: the largest text field is cut and flagged
	out, err = render(item{ID: 1, Body: strings.Repeat("y", 5000)}, nil, 1000)
	if err != nil || len(out) > 1000 || !strings.Contains(out, `"truncated":true`) {
		t.Fatalf("%d %v", len(out), err)
	}
}

func TestCheckFieldsListsAllowed(t *testing.T) {
	err := CheckFields([]string{"nope"}, item{})
	if err == nil || !strings.Contains(err.Error(), "allowed: id, body") {
		t.Fatal(err)
	}
	if _, err := DecodeCursor("garbage!"); err == nil {
		t.Fatal("bad cursor accepted")
	}
}

func TestRegistryInvariants(t *testing.T) {
	seen := map[string]bool{}
	for _, tl := range DefaultRegistry().All() {
		if seen[tl.Name] || len(tl.Description) > 300 || tl.Run == nil {
			t.Errorf("bad tool %s", tl.Name)
		}
		seen[tl.Name] = true
		if _, err := schemaFor(tl); err != nil {
			t.Error(err)
		}
	}
}
