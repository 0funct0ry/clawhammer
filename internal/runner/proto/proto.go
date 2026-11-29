// Package proto defines the Runner protocol (SPEC §13.9): the Go interface the
// scheduler exposes and the JSON payloads exchanged. The embedded Runner calls it
// in-process; M14 adds HTTP adapters. A Runner taking a Job is a "claim", never a Lease.
package proto

import (
	"context"
	"time"
)

// Server is what a Runner calls on the scheduler.
type Server interface {
	Register(ctx context.Context, r RunnerInfo) (runnerID string, err error)
	// Claim blocks up to wait for a Job; it returns nil, nil when none became available.
	Claim(ctx context.Context, runnerID string, wait time.Duration) (*JobPayload, error)
	// Start marks a claimed Job running and starts its timeout clock (timeout 0 = none).
	Start(ctx context.Context, jobID string, timeout time.Duration) error
	// Heartbeat returns true when the Job must be cancelled.
	Heartbeat(ctx context.Context, jobID string) (cancel bool, err error)
	AppendLogs(ctx context.Context, jobID string, attempt int, batch []LogLine) error
	StepUpdate(ctx context.Context, jobID string, u StepUpdate) error
	Complete(ctx context.Context, jobID string, res Result) error
}

// RunnerInfo describes a Runner at registration.
type RunnerInfo struct {
	Name           string   `json:"name"`
	Kind           string   `json:"kind"` // embedded|standalone
	Executor       string   `json:"executor"`
	Labels         []string `json:"labels"`
	Version        string   `json:"version"`
	OS             string   `json:"os"`
	Arch           string   `json:"arch"`
	MaxConcurrency int      `json:"max_concurrency"`
	AllowShell     bool     `json:"allow_shell"`
	Status         string   `json:"status"` // online|offline|disabled|unavailable
	StatusDetail   string   `json:"status_detail,omitempty"`
}

// StepSpec is one Step of a claimed Job.
type StepSpec struct {
	Idx             int               `json:"idx"`
	Name            string            `json:"name"`
	Run             string            `json:"run"`
	Shell           string            `json:"shell,omitempty"`
	Env             map[string]string `json:"env,omitempty"`
	Workdir         string            `json:"workdir,omitempty"`
	Timeout         string            `json:"timeout,omitempty"`
	When            string            `json:"when,omitempty"`
	ContinueOnError bool              `json:"continue_on_error,omitempty"`
}

// JobPayload is everything a Runner needs to execute a Job.
type JobPayload struct {
	JobID        string            `json:"job_id"`
	RunID        string            `json:"run_id"`
	RunNumber    int               `json:"run_number"`
	Attempt      int               `json:"attempt"`
	JobKey       string            `json:"job_key"`
	RepoOwner    string            `json:"repo_owner"`
	RepoName     string            `json:"repo_name"`
	CloneURL     string            `json:"clone_url"`
	CloneToken   string            `json:"clone_token,omitempty"`
	TokenExpires time.Time         `json:"token_expires,omitempty"`
	SHA          string            `json:"sha"`
	Ref          string            `json:"ref"`
	FetchRefspec string            `json:"fetch_refspec,omitempty"`
	Depth        int               `json:"depth"`
	Image        string            `json:"image"`
	Env          map[string]string `json:"env,omitempty"`
	Steps        []StepSpec        `json:"steps"`
	CPUs         float64           `json:"cpus,omitempty"`
	Memory       string            `json:"memory,omitempty"`
	Timeout      string            `json:"timeout"`
	Labels       []string          `json:"labels,omitempty"`
	Context      map[string]any    `json:"context,omitempty"`
	Shell        string            `json:"shell,omitempty"`
	Executor     string            `json:"executor,omitempty"`
	Notices      []string          `json:"notices,omitempty"` // logged at the top of Set up job
	Services     []any             `json:"services"`          // always empty in M13
	Secrets      map[string]string `json:"secrets"`           // always empty in M13
}

// LogLine is one stored log line.
type LogLine struct {
	N      int       `json:"n"`
	Step   int       `json:"step"` // -1 = Set up job
	TS     time.Time `json:"ts"`
	Stream string    `json:"stream"`
	Text   string    `json:"text"`
}

// StepUpdate reports a Step state change.
type StepUpdate struct {
	Idx        int    `json:"idx"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion,omitempty"`
	Ignored    bool   `json:"ignored,omitempty"`
	ExitCode   int    `json:"exit_code,omitempty"`
}

// Result is the final outcome of a Job attempt.
type Result struct {
	Conclusion     string `json:"conclusion"` // success|failure|cancelled|timed_out
	Infrastructure bool   `json:"infrastructure,omitempty"`
	Reason         string `json:"reason,omitempty"`
}
