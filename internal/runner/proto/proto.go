// Package proto defines the Runner protocol (SPEC §13.9): the Go interface the
// scheduler exposes and the JSON payloads exchanged. The embedded Runner calls it
// in-process; M14 adds HTTP adapters. A Runner taking a Job is a "claim", never a Lease.
package proto

import (
	"context"
	"time"
)

// Version is the Runner protocol version; the HTTP adapters answer 426 to any other.
const Version = 1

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
	// ReportArtifact registers an uploaded Artifact object (the Runner already stored it under the
	// payload's BlobKey); the server verifies it and applies quotas.
	ReportArtifact(ctx context.Context, jobID string, a ArtifactReport) error
	// CommitCache registers a saved cache object; the server rejects duplicates and evicts by LRU.
	CommitCache(ctx context.Context, jobID string, c CacheCommit) error
	// SetCacheResults records the per-Job hit/partial/miss/error outcomes.
	SetCacheResults(ctx context.Context, jobID string, rs []CacheResult) error
	// ReportFiles ships raw report files (M15, additive). The server parses them; it is called before Complete.
	// Older servers answer 404, which a Runner treats as "not supported".
	ReportFiles(ctx context.Context, jobID string, files []ReportFile) error
}

// ReportSpec is a `reports:` entry of the Job.
type ReportSpec struct {
	Format string `json:"format"`
	Path   string `json:"path"`
}

// ReportFile is one collected report, sent raw. StepIndex is -1 when unknown. Missing marks a declared
// non-glob path that did not exist (Data is empty).
type ReportFile struct {
	Format    string `json:"format"`
	Path      string `json:"path"`
	StepIndex int    `json:"step_index"`
	Missing   bool   `json:"missing,omitempty"`
	Data      []byte `json:"data,omitempty"`
}

// ServiceSpec is one sidecar container of a Job; env is rendered at claim time.
type ServiceSpec struct {
	Name        string            `json:"name"`
	Image       string            `json:"image"`
	Env         map[string]string `json:"env,omitempty"`
	Ports       []int             `json:"ports,omitempty"` // informational: never published to the host
	Command     []string          `json:"command,omitempty"`
	Healthcheck *HealthSpec       `json:"healthcheck,omitempty"`
}

// HealthSpec is a service healthcheck.
type HealthSpec struct {
	Command  []string `json:"command"`
	Interval string   `json:"interval,omitempty"` // duration, default 5s
	Retries  int      `json:"retries,omitempty"`  // default 10
}

// ArtifactSpec tells the Runner what to upload after the Job. BlobKey is chosen by the server;
// MaxBytes caps the compressed size (0 = unlimited, -1 = quota exhausted, do not upload).
type ArtifactSpec struct {
	Name     string   `json:"name"`
	Paths    []string `json:"paths"`
	When     string   `json:"when"` // always|success|failure
	BlobKey  string   `json:"blob_key"`
	MaxBytes int64    `json:"max_bytes"`
}

// ArtifactReport is what the Runner sends after a successful upload.
type ArtifactReport struct {
	Name      string `json:"name"`
	BlobKey   string `json:"blob_key"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	FileCount int    `json:"file_count"`
}

// CachePlan is one cache entry resolved by the server at claim time. RestoreKey (a blob key) is
// set on a hit or partial hit; SaveKey is set when a save should follow a successful Job.
type CachePlan struct {
	Key        string   `json:"key"`
	Version    string   `json:"version"`
	Paths      []string `json:"paths"`
	Result     string   `json:"result"` // hit|partial|miss
	MatchedKey string   `json:"matched_key,omitempty"`
	RestoreKey string   `json:"restore_key,omitempty"`
	SaveKey    string   `json:"save_key,omitempty"`
	MaxBytes   int64    `json:"max_bytes"`
}

// CacheCommit registers a saved cache object.
type CacheCommit struct {
	Key     string `json:"key"`
	Version string `json:"version"`
	BlobKey string `json:"blob_key"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
}

// CacheResult is the recorded outcome of one cache entry for a Job.
type CacheResult struct {
	Key        string `json:"key"`
	MatchedKey string `json:"matched_key,omitempty"`
	Result     string `json:"result"` // hit|partial|miss|error|skipped
	SizeBytes  int64  `json:"size_bytes,omitempty"`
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
	Services     []ServiceSpec     `json:"services,omitempty"`
	// ForkPR marks a Run from a fork pull request: the shell executor refuses it.
	ForkPR    bool              `json:"fork_pr,omitempty"`
	Artifacts []ArtifactSpec    `json:"artifacts,omitempty"`
	Caches    []CachePlan       `json:"caches,omitempty"`
	Reports   []ReportSpec      `json:"reports,omitempty"`
	Secrets   map[string]string `json:"secrets"` // always empty in M13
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
