package domain

import (
	"strings"
	"time"
)

// Plan statuses (SPEC §14.6).
const (
	PlanProposed         = "proposed"
	PlanApproved         = "approved"
	PlanChangesRequested = "changes_requested"
	PlanRejected         = "rejected"
	PlanSuperseded       = "superseded"
)

// Plan file change kinds.
var PlanChangeKinds = []string{"add", "modify", "delete", "rename"}

// PlanFile is one file a Plan intends to touch.
type PlanFile struct {
	Path   string `json:"path"`
	Change string `json:"change"`
	Reason string `json:"reason,omitempty"`
}

// PlanTests describes how a Plan will be verified.
type PlanTests struct {
	Strategy string   `json:"strategy,omitempty"`
	Commands []string `json:"commands,omitempty"`
}

// PlanDoc is the Plan document an Agent submits (SPEC §14.6).
type PlanDoc struct {
	Summary               string     `json:"summary"`
	Approach              string     `json:"approach,omitempty"`
	Files                 []PlanFile `json:"files"`
	Tests                 PlanTests  `json:"tests"`
	Risks                 []string   `json:"risks,omitempty"`
	OutOfScope            []string   `json:"out_of_scope,omitempty"`
	EstimatedChangedLines int        `json:"estimated_changed_lines,omitempty"`
}

// Validate checks the document and normalizes empty change kinds to "modify".
func (d *PlanDoc) Validate() error {
	if strings.TrimSpace(d.Summary) == "" {
		return Err(ErrInvalid, "plan.invalid", "plan summary is required")
	}
	if len(d.Files) == 0 {
		return Err(ErrInvalid, "plan.invalid", "plan must list at least one file")
	}
	for i := range d.Files {
		f := &d.Files[i]
		f.Path = strings.TrimPrefix(strings.TrimSpace(f.Path), "./")
		if f.Path == "" {
			return Err(ErrInvalid, "plan.invalid", "plan file path is empty")
		}
		if f.Change == "" {
			f.Change = "modify"
		}
		ok := false
		for _, k := range PlanChangeKinds {
			ok = ok || k == f.Change
		}
		if !ok {
			return Err(ErrInvalid, "plan.invalid", "plan file change must be one of add, modify, delete, rename: "+f.Path)
		}
	}
	if d.EstimatedChangedLines < 0 {
		return Err(ErrInvalid, "plan.invalid", "estimated_changed_lines must not be negative")
	}
	return nil
}

// Plan is one revision of a Plan on an Issue or Pull Request.
type Plan struct {
	ID           string     `json:"id"`
	RepoID       string     `json:"repo_id"`
	Number       int        `json:"number"`
	Revision     int        `json:"revision"`
	Status       string     `json:"status"`
	AuthorID     string     `json:"author_id"`
	Author       string     `json:"author"`
	Doc          PlanDoc    `json:"doc"`
	DecidedBy    string     `json:"decided_by,omitempty"`
	DecisionNote string     `json:"decision_note,omitempty"`
	AutoApproved bool       `json:"auto_approved,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	DecidedAt    *time.Time `json:"decided_at,omitempty"`
}

// Trajectory step kinds (SPEC §14.7).
var TrajectoryKinds = []string{"note", "thought", "tool_call", "tool_result", "command", "edit", "test", "decision"}

// TrajectoryStep is one JSONL entry of a Trajectory.
type TrajectoryStep struct {
	T     int64          `json:"t"`
	Kind  string         `json:"kind"`
	Title string         `json:"title"`
	Data  map[string]any `json:"data,omitempty"`
}

// TrajectorySummary is computed on upload.
type TrajectorySummary struct {
	Steps          int   `json:"steps"`
	Commands       int   `json:"commands"`
	TestIterations int   `json:"test_iterations"`
	DurationMS     int64 `json:"duration_ms"`
}

// Trajectory is an uploaded, redacted Agent session record attached to a PR or a Run.
type Trajectory struct {
	ID         string            `json:"id"`
	RepoID     string            `json:"repo_id"`
	PRNumber   int               `json:"pr_number,omitempty"`
	RunNumber  int               `json:"run_number,omitempty"`
	Agent      string            `json:"agent"`
	Client     string            `json:"client,omitempty"`
	Model      string            `json:"model,omitempty"`
	StartedAt  *time.Time        `json:"started_at,omitempty"`
	UploadedBy string            `json:"uploaded_by"`
	Summary    TrajectorySummary `json:"summary"`
	Bytes      int               `json:"bytes"`
	CreatedAt  time.Time         `json:"created_at"`
	Steps      []TrajectoryStep  `json:"steps,omitempty"`
}
