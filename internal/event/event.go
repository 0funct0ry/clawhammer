// Package event defines the public Event envelope and the per-type payloads (SPEC §17.1, M16 D2).
// Stored type names are canonical and never renamed.
package event

import (
	"encoding/json"
	"strings"
	"time"
)

// Version is the envelope schema version.
const Version = 1

// MaxPayload bounds a serialized payload (D2).
const MaxPayload = 64 << 10

// Actor identifies who caused an Event.
type Actor struct {
	Slug    string `json:"slug"`
	Kind    string `json:"kind"` // user|agent|system
	Sponsor string `json:"sponsor,omitempty"`
}

// System is the actor of Events nobody caused.
var System = Actor{Slug: "system", Kind: "system"}

// Envelope is what SSE and Webhooks publish.
type Envelope struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Version int             `json:"version"`
	At      time.Time       `json:"at"`
	Owner   string          `json:"owner"`
	Repo    string          `json:"repo,omitempty"`
	Actor   Actor           `json:"actor"`
	URL     string          `json:"url,omitempty"`
	Data    json.RawMessage `json:"data"`
}

// Emitted lists every type the server emits today; Reserved are documented but not emitted yet.
var Emitted = []string{
	"repo.created", "repo.updated", "repo.deleted", "repo.archived", "repo.unarchived",
	"repo.transfer_requested", "repo.transfer_accepted", "repo.transfer_rejected",
	"push", "tag.created", "tag.deleted",
	"issue.opened", "issue.edited", "issue.closed", "issue.reopened", "issue.labeled", "issue.assigned", "issue.deleted",
	"comment.created", "comment.edited", "comment.deleted",
	"pull.opened", "pull.updated", "pull.ready", "pull.draft", "pull.merged", "pull.closed", "pull.reopened", "pull.review_requested",
	"review.submitted", "review.dismissed", "review_thread.resolved",
	"run.queued", "run.started", "run.completed", "job.started", "job.completed",
	"release.published",
	"mirror.synced", "mirror.failed", "migration.completed", "migration.failed",
	"agent.paused", "agent.resumed", "policy.denied",
	"lease.claimed", "lease.renewed", "lease.released", "lease.expired", "lease.broken",
	"plan.proposed", "plan.decided", "trajectory.attached",
}

// Reserved types arrive with later milestones.
var Reserved = []string{}

// AgentOnly reports types visible only to Agent features' Sponsor or Org owner (D4).
func AgentOnly(typ string) bool {
	return typ == "policy.denied" || typ == "agent.paused" || typ == "agent.resumed" || strings.HasPrefix(typ, "lease.") || strings.HasPrefix(typ, "plan.") || typ == "trajectory.attached"
}

// Ping is the payload of the synchronous test delivery; it is never stored in the outbox.
type Ping struct {
	Zen       string `json:"zen"`
	WebhookID string `json:"webhook_id"`
}

// Push is the payload of `push` (D1.5).
type Push struct {
	Ref       string       `json:"ref"`
	Kind      string       `json:"kind"` // branch|tag
	Before    string       `json:"before"`
	After     string       `json:"after"`
	Forced    bool         `json:"forced"`
	Commits   []PushCommit `json:"commits"`
	Truncated bool         `json:"truncated"`
}

// PushCommit is a commit summary inside Push (subject only).
type PushCommit struct {
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
}

// Subject is the payload of issue.*, pull.* and review.* Events (extra fields stay in Extra).
type Subject struct {
	Number int    `json:"number"`
	Title  string `json:"title,omitempty"`
	State  string `json:"state,omitempty"`
}

// Comment is the payload of comment.*.
type Comment struct {
	Number    int    `json:"number"`
	CommentID string `json:"comment_id"`
}

// RunData is the payload of run.* and job.*.
type RunData struct {
	Run        string `json:"run"`
	Number     int    `json:"number"`
	Stem       string `json:"stem"`
	SHA        string `json:"sha"`
	Ref        string `json:"ref"`
	Conclusion string `json:"conclusion,omitempty"`
}

// RepoData is the payload of repo.*.
type RepoData struct {
	Repo       string `json:"repo,omitempty"`
	ForkedFrom string `json:"forked_from,omitempty"`
	To         string `json:"to,omitempty"`
	From       string `json:"from,omitempty"`
}

// TagData is the payload of tag.*.
type TagData struct {
	Tag string `json:"tag"`
	SHA string `json:"sha,omitempty"`
}

// Truncate bounds data to MaxPayload: oversized payloads are replaced by {"truncated":true}.
func Truncate(data json.RawMessage) json.RawMessage {
	if len(data) <= MaxPayload {
		return data
	}
	return json.RawMessage(`{"truncated":true}`)
}

// WithTruncated returns data with "truncated": true merged in when it was cut.
func WithTruncated(data json.RawMessage) json.RawMessage { return Truncate(data) }

// ReleaseData is the payload of release.published (M17 R10). It never carries the notes body.
type ReleaseData struct {
	ReleaseID  string   `json:"release_id"`
	Tag        string   `json:"tag"`
	Title      string   `json:"title"`
	Prerelease bool     `json:"prerelease"`
	TargetSHA  string   `json:"target_sha"`
	Author     string   `json:"author"`
	Assets     []string `json:"assets"`
	HTMLURL    string   `json:"html_url"`
}
