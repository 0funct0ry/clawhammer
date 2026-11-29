package cron

import (
	"testing"
	"time"
)

func TestParseErrors(t *testing.T) {
	for _, s := range []string{"", "* * * *", "@hourly", "60 * * * *", "* 24 * * *", "* * 0 * *", "* * * 13 *", "*/0 * * * *", "a * * * *", "1-70 * * * *", "5-1 * * * *", "1,,2 * * * *"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestNext(t *testing.T) {
	utc := time.UTC
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, utc); return v }
	for _, c := range []struct{ spec, from, want string }{
		{"*/15 * * * *", "2025-01-01 10:07", "2025-01-01 10:15"},
		{"0 4 * * 1", "2025-01-01 00:00", "2025-01-06 04:00"}, // Monday
		{"30 2 29 2 *", "2025-01-01 00:00", "2028-02-29 02:30"},
		{"0 0 1 jan,jul *", "2025-02-01 00:00", "2025-07-01 00:00"},
		{"0 9 * * mon-fri", "2025-01-03 09:00", "2025-01-06 09:00"},
		{"0 0 13 * 5", "2025-01-01 00:00", "2025-01-03 00:00"}, // dom OR dow
		{"0 0 * * 7", "2025-01-01 00:00", "2025-01-05 00:00"},  // 7 = Sunday
		{"5/20 * * * *", "2025-01-01 00:06", "2025-01-01 00:25"},
	} {
		s, err := Parse(c.spec)
		if err != nil {
			t.Fatal(c.spec, err)
		}
		if got := s.Next(at(c.from)); !got.Equal(at(c.want)) {
			t.Errorf("%s from %s = %v, want %s", c.spec, c.from, got, c.want)
		}
	}
}

func TestDSTLondon(t *testing.T) {
	loc, err := Location("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := Parse("30 1 * * *")
	// 2025-03-30 01:30 does not exist in London (clocks jump 01:00 -> 02:00): the run is skipped that day.
	from := time.Date(2025, 3, 29, 2, 0, 0, 0, loc)
	n := s.Next(from)
	if n.Day() != 31 {
		t.Fatalf("expected the nonexistent 01:30 on 30 March to be skipped, got %v", n)
	}
	// a normal day keeps local time across the change
	s2, _ := Parse("0 12 * * *")
	a := s2.Next(time.Date(2025, 3, 28, 13, 0, 0, 0, loc))
	b := s2.Next(a)
	if a.Hour() != 12 || b.Hour() != 12 || b.Sub(a) != 23*time.Hour {
		t.Fatalf("%v %v", a, b)
	}
}

func TestMinGap(t *testing.T) {
	for spec, ok := range map[string]bool{"*/5 * * * *": true, "*/4 * * * *": false, "* * * * *": false, "0,3 * * * *": false, "0 * * * *": true, "0 4 * * 1": true, "0,5 4 * * *": true} {
		s, _ := Parse(spec)
		if got := s.MinGap(time.UTC) >= MinInterval; got != ok {
			t.Errorf("%s ok=%v want %v (gap %v)", spec, got, ok, s.MinGap(time.UTC))
		}
	}
}

func TestLocation(t *testing.T) {
	if _, err := Location("Nowhere/Land"); err == nil {
		t.Fatal("unknown zone must fail")
	}
	if l, _ := Location(""); l != time.UTC {
		t.Fatal("default is UTC")
	}
}

func FuzzCron(f *testing.F) {
	for _, s := range []string{"*/5 * * * *", "0 4 * * 1", "a b c d e", "1-5/2 0-23 1,2 jan-mar mon"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		sc, err := Parse(s)
		if err != nil {
			return
		}
		sc.Next(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	})
}
