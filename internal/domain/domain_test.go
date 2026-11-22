package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateSlug(t *testing.T) {
	ok := []string{"a", "daniel", "a-b", "x1", strings.Repeat("a", 39)}
	bad := []string{"", "-a", "a-", "A", "a_b", "a b", strings.Repeat("a", 40), "api", "settings", "agents"}
	for _, s := range ok {
		if err := ValidateSlug(s); err != nil {
			t.Errorf("%q should be valid: %v", s, err)
		}
	}
	for _, s := range bad {
		if err := ValidateSlug(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q should be invalid", s)
		}
	}
}

func TestIDsSortable(t *testing.T) {
	prev := NewID()
	if len(prev) != 26 {
		t.Fatal(len(prev))
	}
	for i := 0; i < 100; i++ {
		n := NewID()
		if n <= prev {
			t.Fatal("not monotonic")
		}
		prev = n
	}
}

func TestNormalizeEmail(t *testing.T) {
	if e, err := NormalizeEmail(" A@B.io "); err != nil || e != "a@b.io" {
		t.Fatal(e, err)
	}
	if _, err := NormalizeEmail("nope"); err == nil {
		t.Fatal("want error")
	}
}
