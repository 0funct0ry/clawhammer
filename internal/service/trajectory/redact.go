package trajectory

import (
	"regexp"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Mask replaces a redacted value.
const Mask = "[REDACTED]"

var patterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}\b`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
	regexp.MustCompile(`\bclh_[A-Za-z0-9_]{16,}\b`),
}

// keyed matches `password=...`, `token: ...`, `Authorization: Bearer ...` style assignments and keeps the key.
var keyed = regexp.MustCompile(`(?i)\b((?:[a-z0-9_]*(?:password|passwd|secret|token|api[_-]?key|access[_-]?key)[a-z0-9_]*)["']?\s*[:=]\s*["']?|bearer\s+)([^\s"',;&]{4,})`)

// Redactor removes secrets from Trajectory text.
type Redactor struct{ values []string }

// NewRedactor builds a Redactor that also masks the given configured Secret values (longest first).
func NewRedactor(secretValues []string) *Redactor {
	var vs []string
	for _, v := range secretValues {
		if len(v) >= 4 {
			vs = append(vs, v)
		}
	}
	sort.Slice(vs, func(i, j int) bool { return len(vs[i]) > len(vs[j]) })
	return &Redactor{values: vs}
}

// String redacts one string.
func (r *Redactor) String(s string) string {
	for _, v := range r.values {
		s = strings.ReplaceAll(s, v, Mask)
	}
	for _, re := range patterns {
		s = re.ReplaceAllString(s, Mask)
	}
	return keyed.ReplaceAllString(s, "${1}"+Mask)
}

func (r *Redactor) value(v any) any {
	switch x := v.(type) {
	case string:
		return r.String(x)
	case []any:
		for i := range x {
			x[i] = r.value(x[i])
		}
		return x
	case map[string]any:
		for k, e := range x {
			x[k] = r.value(e)
		}
		return x
	}
	return v
}

// Steps redacts titles and every string inside data, in place.
func (r *Redactor) Steps(steps []domain.TrajectoryStep) {
	for i := range steps {
		steps[i].Title = r.String(steps[i].Title)
		for k, e := range steps[i].Data {
			steps[i].Data[k] = r.value(e)
		}
	}
}
