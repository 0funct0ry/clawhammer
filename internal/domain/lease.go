package domain

import "time"

// Lease target kinds (SPEC §14.5).
const (
	LeaseIssue  = "issue"
	LeaseBranch = "branch"
	LeasePath   = "path"
)

// Lease is a time-bounded, renewable lock by a Principal on an Issue, a branch or a path glob.
type Lease struct {
	ID             string     `json:"id"`
	RepoID         string     `json:"repo_id"`
	HolderID       string     `json:"holder_id"`
	Holder         string     `json:"holder"` // slug
	TargetKind     string     `json:"target_kind"`
	Target         string     `json:"target"`
	Purpose        string     `json:"purpose,omitempty"`
	AcquiredAt     time.Time  `json:"acquired_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	RenewCount     int        `json:"renew_count"`
	ReleasedAt     *time.Time `json:"released_at,omitempty"`
	ReleasedReason string     `json:"released_reason,omitempty"`
}

// Active reports whether the Lease is held (not released) and unexpired at now.
func (l *Lease) Active(now time.Time) bool {
	return l.ReleasedAt == nil && l.ExpiresAt.After(now)
}
