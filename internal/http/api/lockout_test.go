package api

import (
	"testing"
	"time"
)

func TestLockoutBacksOffExponentiallyAndClearsOnSuccess(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	l := NewLockout()
	l.Now = func() time.Time { return now }
	for i := 0; i < 5; i++ {
		if l.Check("1.1.1.1", "Sarah") != 0 {
			t.Fatalf("attempt %d must be free", i)
		}
		l.Fail("1.1.1.1", "Sarah")
	}
	if w := l.Check("1.1.1.1", "sarah"); w != 30*time.Second {
		t.Fatalf("first lock = %v", w)
	}
	// the account is locked from another address too (case-insensitive), the other address is not locked by account alone...
	if l.Check("9.9.9.9", " SARAH ") == 0 {
		t.Fatal("account lock must hold across IPs")
	}
	if l.Check("9.9.9.9", "someone-else") != 0 {
		t.Fatal("unrelated attempts must not be locked")
	}
	now = now.Add(31 * time.Second)
	l.Fail("1.1.1.1", "sarah")
	if w := l.Check("1.1.1.1", "sarah"); w != 60*time.Second {
		t.Fatalf("second lock = %v", w)
	}
	for i := 0; i < 20; i++ {
		now = now.Add(time.Hour)
		l.Fail("1.1.1.1", "sarah")
	}
	if w := l.Check("1.1.1.1", "sarah"); w != 15*time.Minute {
		t.Fatalf("lock must cap at 15m, got %v", w)
	}
	l.Succeed("1.1.1.1", "sarah")
	if l.Check("1.1.1.1", "sarah") != 0 {
		t.Fatal("success must clear the lock")
	}
}
