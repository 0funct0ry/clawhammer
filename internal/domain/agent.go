package domain

import (
	"slices"
	"strings"
	"time"
)

// TokenAgent is the kind of an Agent token; its secrets start with AgentTokenPrefix.
const (
	TokenAgent       = "agent"
	AgentTokenPrefix = "cwh_agt_"
)

// Capabilities an Agent may be declared with (SPEC §14.2).
const (
	CapRead               = "read"
	CapIssuesComment      = "issues.comment"
	CapIssuesWrite        = "issues.write"
	CapPlansPropose       = "plans.propose"
	CapPRsOpen            = "prs.open"
	CapPRsReview          = "prs.review"
	CapPush               = "push"
	CapRunsTrigger        = "runs.trigger"
	CapMerge              = "merge"
	CapLeases             = "leases"
	CapTrajectoriesUpload = "trajectories.upload"
)

// AllCapabilities lists every capability.
var AllCapabilities = []string{CapRead, CapIssuesComment, CapIssuesWrite, CapPlansPropose, CapPRsOpen, CapPRsReview,
	CapPush, CapRunsTrigger, CapMerge, CapLeases, CapTrajectoriesUpload}

// DefaultCapabilities is every capability except merge.
func DefaultCapabilities() []string {
	out := []string{}
	for _, c := range AllCapabilities {
		if c != CapMerge {
			out = append(out, c)
		}
	}
	return out
}

// Agent clients the UI offers; any other value is stored as given.
var AgentClients = []string{"claude-code", "codex", "cursor", "custom"}

// Agent is an Agent Principal: accountable to a Sponsor (SPEC §14.1).
type Agent struct {
	ID           string     `json:"id"`
	Slug         string     `json:"slug"`
	DisplayName  string     `json:"display_name"`
	OwnerKind    string     `json:"owner_kind"`
	OwnerID      string     `json:"owner_id"`
	Owner        string     `json:"owner"` // owner slug
	SponsorID    string     `json:"-"`
	Sponsor      string     `json:"sponsor"` // sponsor slug
	Provider     string     `json:"provider"`
	Model        string     `json:"model"`
	Client       string     `json:"client"`
	Capabilities []string   `json:"capabilities"`
	Description  string     `json:"description"`
	PausedAt     *time.Time `json:"paused_at,omitempty"`
	PauseReason  string     `json:"pause_reason,omitempty"`
	Paused       bool       `json:"paused"` // paused, or its Sponsor is disabled
	CreatedAt    time.Time  `json:"created_at"`
}

// Has reports whether the Agent declared capability c.
func (a *Agent) Has(c string) bool { return slices.Contains(a.Capabilities, c) }

// ValidCapabilities reports the first unknown capability, if any.
func ValidCapabilities(caps []string) (bad string, ok bool) {
	for _, c := range caps {
		if !slices.Contains(AllCapabilities, c) {
			return c, false
		}
	}
	return "", true
}

// GeneratedBy returns the value of the last Generated-by trailer of a commit message, if any.
// The canonical form is `Generated-by: <agent-slug> (<provider>/<model>)` (SPEC §10.3).
func GeneratedBy(message string) (string, bool) {
	msg := strings.TrimRight(strings.ReplaceAll(message, "\r\n", "\n"), "\n ")
	i := strings.LastIndex(msg, "\n\n")
	if i < 0 {
		return "", false // a message with no body paragraph has no trailer block
	}
	val, found := "", false
	for _, line := range strings.Split(msg[i+2:], "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "generated-by") {
			val, found = strings.TrimSpace(v), true
		}
	}
	return val, found
}

// GeneratedByMatches reports whether a Generated-by value names the Agent slug.
func GeneratedByMatches(value, slug string) bool {
	name, _, _ := strings.Cut(strings.TrimSpace(value), " ")
	return strings.TrimPrefix(strings.ToLower(name), "@") == strings.ToLower(slug)
}
