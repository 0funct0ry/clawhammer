package app

import (
	"strings"
	"testing"
)

func TestRedactURL(t *testing.T) {
	if got := RedactURL("postgres://u:secret@h/db"); strings.Contains(got, "secret") {
		t.Fatalf("password leaked: %s", got)
	}
	if got := RedactURL("sqlite:///x/clawhammer.db"); got != "sqlite:///x/clawhammer.db" {
		t.Fatalf("got %s", got)
	}
}

func TestRedactURLQueryAndMalformed(t *testing.T) {
	for _, raw := range []string{
		"postgres://h/db?sslmode=disable&password=hunter2",
		"postgres://u@h/db?sslpassword=hunter2",
		"postgres://u:hun%zzter2@h/db", // invalid escape: does not parse
	} {
		if got := RedactURL(raw); strings.Contains(got, "hunter2") || strings.Contains(got, "hun%zz") {
			t.Fatalf("secret leaked for %q: %s", raw, got)
		}
	}
	if got := RedactURL("postgres://h/db?sslmode=disable"); !strings.Contains(got, "sslmode=disable") {
		t.Fatalf("non-secret query dropped: %s", got)
	}
}
