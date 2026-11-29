package model

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Duration is a length of time written as a Go duration with an extra `d`
// suffix for days, for example `90s`, `1h30m` or `7d`. Valid range 1s–30d.
type Duration struct {
	Src string
	D   time.Duration
}

// MarshalJSON encodes the duration as its source text.
func (d Duration) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(d.Src)), nil }

// IsZero reports whether the duration is unset.
func (d Duration) IsZero() bool { return d.Src == "" }

var durPart = regexp.MustCompile(`^(\d+(?:\.\d+)?)(d|h|m|s|ms)`)

// ParseDuration parses Go-style durations with a `d` day unit; the result
// must be between one second and thirty days.
func ParseDuration(s string) (Duration, error) {
	rest := s
	var total time.Duration
	if rest == "" {
		return Duration{}, fmt.Errorf("empty duration")
	}
	for rest != "" {
		m := durPart.FindStringSubmatch(rest)
		if m == nil {
			return Duration{}, fmt.Errorf("invalid duration %q (examples: 90s, 20m, 1h30m, 7d)", s)
		}
		n, _ := strconv.ParseFloat(m[1], 64)
		unit := map[string]time.Duration{"d": 24 * time.Hour, "h": time.Hour, "m": time.Minute, "s": time.Second, "ms": time.Millisecond}[m[2]]
		total += time.Duration(n * float64(unit))
		rest = rest[len(m[0]):]
	}
	if total < time.Second || total > 30*24*time.Hour {
		return Duration{}, fmt.Errorf("duration %q out of range (1s to 30d)", s)
	}
	return Duration{Src: s, D: total}, nil
}

// Size is a byte quantity such as `512MiB`; units B, KiB, MiB, GiB, TiB.
type Size struct {
	Src   string
	Bytes int64
}

// MarshalJSON encodes the size as its source text.
func (s Size) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(s.Src)), nil }

// IsZero reports whether the size is unset.
func (s Size) IsZero() bool { return s.Src == "" }

var sizeRe = regexp.MustCompile(`^(\d+)(B|KiB|MiB|GiB|TiB)$`)

// ParseSize parses a size like `512MiB`.
func ParseSize(s string) (Size, error) {
	m := sizeRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return Size{}, fmt.Errorf("invalid size %q (examples: 512MiB, 2GiB)", s)
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return Size{}, fmt.Errorf("invalid size %q", s)
	}
	mult := map[string]int64{"B": 1, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40}[m[2]]
	if n > (1<<62)/mult {
		return Size{}, fmt.Errorf("size %q too large", s)
	}
	return Size{Src: s, Bytes: n * mult}, nil
}

// Expr is a string that may contain `${ expr }` interpolations. It is kept
// as source text; the expr package parses it.
type Expr string

// Cond is a bare expression (used by `when`), kept as source text.
type Cond string
