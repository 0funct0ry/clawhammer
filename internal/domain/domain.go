// Package domain holds vocabulary types, IDs, errors and slug rules shared by
// every layer (SPEC §3.2, §6.1).
package domain

import (
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// Typed errors; the HTTP layer maps them to problem+json statuses.
var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid")
	ErrDenied   = errors.New("denied")
	// ErrTooLarge maps to 413 and ErrUnavailable to 503 (with Retry-After: 5).
	ErrTooLarge    = errors.New("too large")
	ErrUnavailable = errors.New("unavailable")
	// ErrLocked maps to 423 (a paused Agent) and ErrQuota to 429 with Retry-After (M21).
	ErrLocked = errors.New("locked")
	ErrQuota  = errors.New("quota exceeded")
)

// Error is a typed error carrying a stable rule code and a human message.
type Error struct {
	Kind error
	Rule string
	Msg  string
	// RetryAfter is the seconds a client should wait (quota denials); 0 when not applicable.
	RetryAfter int
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Kind }

// Err builds a typed Error.
func Err(kind error, rule, msg string) *Error { return &Error{Kind: kind, Rule: rule, Msg: msg} }

// Principal kinds.
const (
	KindUser  = "user"
	KindAgent = "agent"
)

var (
	idMu      sync.Mutex
	idEntropy = ulid.Monotonic(rand.Reader, 0)
)

// NewID returns a new ULID string (26 chars, sortable).
func NewID() string {
	idMu.Lock()
	defer idMu.Unlock()
	return ulid.MustNew(ulid.Timestamp(time.Now()), idEntropy).String()
}

var slugRE = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$`)

// ReservedSlugs may not be used as a User, Agent or Organization slug (§6.1).
var ReservedSlugs = map[string]bool{
	"api": true, "mcp": true, "admin": true, "setup": true, "login": true, "logout": true,
	"settings": true, "explore": true, "new": true, "assets": true, "healthz": true,
	"readyz": true, "metrics": true, "-": true, ".well-known": true, "docs": true,
	"runners": true, "agents": true,
	// M18: the unmapped-author placeholder, the Mirror system actor and the /migrations route.
	"ghost": true, "mirror": true, "migrations": true,
	// Used by the web UI as top-level routes.
	"sign-in": true, "register": true, "issues": true, "pulls": true, "runs": true, "leases": true,
}

// ValidateSlug checks the global slug rules.
func ValidateSlug(s string) error {
	if !slugRE.MatchString(s) {
		return Err(ErrInvalid, "slug.invalid", "usernames use lowercase letters, digits and hyphens (1–39 chars, not starting or ending with a hyphen)")
	}
	if ReservedSlugs[s] {
		return Err(ErrInvalid, "slug.reserved", "that name is reserved")
	}
	return nil
}

// NormalizeEmail lower-cases and trims an email and does a minimal sanity check.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	at := strings.IndexByte(s, '@')
	if at < 1 || at == len(s)-1 || strings.ContainsAny(s, " \t\r\n") || len(s) > 254 {
		return "", Err(ErrInvalid, "email.invalid", "enter a valid email address")
	}
	return s, nil
}

// User is a human Principal with its personal account (slug = Username).
type User struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"display_name"`
	Email       string     `json:"email,omitempty"`
	IsSiteAdmin bool       `json:"is_site_admin"`
	CreatedAt   time.Time  `json:"created_at"`
	DisabledAt  *time.Time `json:"disabled_at,omitempty"`
	// Kind is "agent" for an Agent Principal acting through a token; empty for a human User.
	Kind     string `json:"kind,omitempty"`
	Bio      string `json:"bio"`
	Website  string `json:"website"`
	Location string `json:"location"`
	// Preferences: theme (system|light|dark), tab size and diff view; blank in other people's profiles.
	Theme    string `json:"theme,omitempty"`
	TabSize  int    `json:"tab_size,omitempty"`
	DiffView string `json:"diff_view,omitempty"`
}

// IsAgent reports whether the principal is an Agent.
func (u User) IsAgent() bool { return u.Kind == KindAgent }

// ValidateTeamSlug checks a Team slug (unique within its Organization, not global).
func ValidateTeamSlug(s string) error {
	if !slugRE.MatchString(s) {
		return Err(ErrInvalid, "slug.invalid", "team names use lowercase letters, digits and hyphens (1–39 chars, not starting or ending with a hyphen)")
	}
	return nil
}

// UserNotFound is the error for an unknown username in an add-member or grant request. The
// message names the User and says what to do next.
func UserNotFound(name string) error {
	return Err(ErrNotFound, "user.not_found", "No user named \u201c"+name+"\u201d exists. Check the spelling, or ask a site admin to invite them to this instance first.")
}
