package domain

import "time"

// Review states (SPEC §9.3).
const (
	ReviewPending          = "pending"
	ReviewCommented        = "commented"
	ReviewApproved         = "approved"
	ReviewChangesRequested = "changes_requested"
	ReviewDismissed        = "dismissed"
)

// Review is a set of inline comments plus a verdict on a Pull Request.
type Review struct {
	ID            string     `json:"id"`
	IssueID       string     `json:"issue_id"`
	Author        Person     `json:"author"`
	State         string     `json:"state"`
	Body          string     `json:"body"`
	BodyHTML      string     `json:"body_html,omitempty"`
	CommitSHA     string     `json:"commit_sha"`
	CreatedAt     time.Time  `json:"created_at"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	DismissedAt   *time.Time `json:"dismissed_at,omitempty"`
	DismissReason string     `json:"dismiss_reason,omitempty"`
}

// ReviewComment is an inline comment on a line or range of a file in a Pull Request.
// Replies carry ParentID; a thread is a root comment plus its replies.
type ReviewComment struct {
	ID         string     `json:"id"`
	IssueID    string     `json:"issue_id"`
	ReviewID   string     `json:"review_id"`
	Author     Person     `json:"author"`
	ParentID   string     `json:"parent_id,omitempty"`
	Path       string     `json:"path"`
	Side       string     `json:"side"`
	Line       int        `json:"line"`
	StartLine  int        `json:"start_line,omitempty"`
	CommitSHA  string     `json:"commit_sha"`
	Body       string     `json:"body"`
	BodyHTML   string     `json:"body_html,omitempty"`
	Outdated   bool       `json:"outdated"`
	Resolved   bool       `json:"resolved"`
	ResolvedBy string     `json:"resolved_by,omitempty"`
	Applied    bool       `json:"applied"`
	Pending    bool       `json:"pending"`
	CreatedAt  time.Time  `json:"created_at"`
	EditedAt   *time.Time `json:"edited_at"`
}

// ReviewRequest asks a Principal to review a Pull Request.
type ReviewRequest struct {
	Reviewer    Person    `json:"reviewer"`
	Source      string    `json:"source"` // manual | codeowners
	RequestedAt time.Time `json:"requested_at"`
}
