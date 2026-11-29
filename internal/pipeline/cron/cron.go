// Package cron parses the 5-field cron expressions allowed in schedule
// triggers and computes their next run times. Time zones come from the
// embedded tzdata so scratch images work.
package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // IANA zones for static binaries on scratch/distroless images
)

// MinInterval is the smallest allowed gap between two runs.
const MinInterval = 5 * time.Minute

// Schedule is a parsed cron expression.
type Schedule struct {
	min, hour, dom, month, dow uint64
	domStar, dowStar           bool
}

var monthNames = map[string]int{"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6, "jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12}
var dowNames = map[string]int{"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6}

// Parse parses "minute hour day-of-month month day-of-week".
func Parse(spec string) (*Schedule, error) {
	f := strings.Fields(spec)
	if len(f) != 5 {
		if strings.HasPrefix(strings.TrimSpace(spec), "@") {
			return nil, fmt.Errorf("%q: @-shortcuts are not accepted; write the 5 fields", spec)
		}
		return nil, fmt.Errorf("%q: expected 5 fields (minute hour day-of-month month day-of-week), found %d", spec, len(f))
	}
	var s Schedule
	var err error
	if s.min, _, err = field(f[0], 0, 59, nil); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if s.hour, _, err = field(f[1], 0, 23, nil); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if s.dom, s.domStar, err = field(f[2], 1, 31, nil); err != nil {
		return nil, fmt.Errorf("day-of-month: %w", err)
	}
	if s.month, _, err = field(f[3], 1, 12, monthNames); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if s.dow, s.dowStar, err = field(f[4], 0, 7, dowNames); err != nil {
		return nil, fmt.Errorf("day-of-week: %w", err)
	}
	if s.dow&(1<<7) != 0 { // 7 is Sunday too
		s.dow |= 1
	}
	return &s, nil
}

func field(s string, lo, hi int, names map[string]int) (set uint64, star bool, err error) {
	star = strings.HasPrefix(s, "*")
	for _, part := range strings.Split(s, ",") {
		if part == "" {
			return 0, false, fmt.Errorf("empty list element in %q", s)
		}
		rng, stepS, hasStep := strings.Cut(part, "/")
		step := 1
		if hasStep {
			if step, err = strconv.Atoi(stepS); err != nil || step < 1 {
				return 0, false, fmt.Errorf("invalid step %q", stepS)
			}
		}
		var a, b int
		switch {
		case rng == "*":
			a, b = lo, hi
			if hi == 7 {
				b = 6
			}
		case strings.Contains(rng, "-"):
			x, y, _ := strings.Cut(rng, "-")
			if a, err = num(x, names); err != nil {
				return 0, false, err
			}
			if b, err = num(y, names); err != nil {
				return 0, false, err
			}
		default:
			if a, err = num(rng, names); err != nil {
				return 0, false, err
			}
			b = a
			if hasStep {
				b = hi
			}
		}
		if a < lo || b > hi || a > b {
			return 0, false, fmt.Errorf("%q is out of range %d-%d", part, lo, hi)
		}
		for v := a; v <= b; v += step {
			set |= 1 << uint(v)
		}
	}
	return set, star, nil
}

func num(s string, names map[string]int) (int, error) {
	if v, ok := names[strings.ToLower(s)]; ok {
		return v, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid value %q", s)
	}
	return v, nil
}

func (s *Schedule) dayMatches(t time.Time) bool {
	d := s.dom&(1<<uint(t.Day())) != 0
	w := s.dow&(1<<uint(t.Weekday())) != 0
	switch {
	case s.domStar || s.dowStar:
		return d && w
	default:
		return d || w // both restricted: either may match (vixie)
	}
}

// Next returns the first matching minute strictly after t, in t's location, or the zero time.
func (s *Schedule) Next(t time.Time) time.Time {
	t = t.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		switch {
		case s.month&(1<<uint(t.Month())) == 0:
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
		case !s.dayMatches(t):
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
		case s.hour&(1<<uint(t.Hour())) == 0:
			t = t.Truncate(time.Hour).Add(time.Hour)
			if t.Minute() != 0 { // zones with odd offsets
				t = t.Add(-time.Duration(t.Minute()) * time.Minute)
			}
		case s.min&(1<<uint(t.Minute())) == 0:
			t = t.Add(time.Minute)
		default:
			return t
		}
	}
	return time.Time{}
}

// MinGap returns the smallest gap between consecutive runs found over a
// 366-day window (capped at 20000 runs, which covers every repeating pattern).
func (s *Schedule) MinGap(loc *time.Location) time.Duration {
	t := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	end := t.AddDate(0, 0, 366)
	prev := s.Next(t.Add(-time.Minute))
	if prev.IsZero() {
		return 0
	}
	gap := time.Duration(1<<63 - 1)
	for i := 0; i < 20000; i++ {
		n := s.Next(prev)
		if n.IsZero() || n.After(end) {
			break
		}
		if g := n.Sub(prev); g < gap {
			gap = g
		}
		prev = n
	}
	if gap == time.Duration(1<<63-1) {
		return 366 * 24 * time.Hour
	}
	return gap
}

// Location loads an IANA zone; the empty name means UTC.
func Location(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	return time.LoadLocation(name)
}
