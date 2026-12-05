package plan

import (
	"strings"

	"github.com/0funct0ry/clawhammer/internal/glob"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// Event kinds.
const (
	KindPush        = "push"
	KindPullRequest = "pull_request"
	KindSchedule    = "schedule"
	KindManual      = "manual"
	KindWebhook     = "webhook"
	KindAgent       = "agent"
)

// MaxPathsForFilter: more changed paths than this count as "all paths changed".
const MaxPathsForFilter = 3000

// PREvent describes a Pull Request event.
type PREvent struct {
	Number int
	Base   string
	Head   string
	Draft  bool
	Labels []string
	// Action is opened, synchronized, reopened or ready.
	Action string
}

// Event is something that may start a Run.
type Event struct {
	Kind string
	// Ref is a full ref (refs/heads/main, refs/tags/v1) or, for convenience, a bare branch name.
	Ref    string
	Before string
	After  string
	Actor  string
	// ActorKind is user or agent.
	ActorKind string
	PR        *PREvent
	// Inputs are raw manual-dispatch inputs.
	Inputs map[string]string
	// ChangedPaths are files changed by the push or Pull Request; PathsKnown says whether they are given.
	ChangedPaths  []string
	PathsKnown    bool
	ScheduleIndex int
	// DefaultBranch is used by schedules without `branch`.
	DefaultBranch string
}

// NormalizeRef turns a bare name into refs/heads/<name>.
func NormalizeRef(ref string) string {
	if ref == "" || strings.HasPrefix(ref, "refs/") {
		return ref
	}
	return "refs/heads/" + ref
}

// BranchName returns the branch of a refs/heads ref, or "".
func BranchName(ref string) string {
	if r := NormalizeRef(ref); strings.HasPrefix(r, "refs/heads/") {
		return strings.TrimPrefix(r, "refs/heads/")
	}
	return ""
}

// TagName returns the tag of a refs/tags ref, or "".
func TagName(ref string) string {
	if strings.HasPrefix(ref, "refs/tags/") {
		return strings.TrimPrefix(ref, "refs/tags/")
	}
	return ""
}

// Match decides whether the event fires the Pipeline's triggers (ELABORATION §8.2).
// The reason explains a refusal, or notes an assumption when the event matched.
func Match(p *model.Pipeline, ev Event) (bool, string) {
	t := p.On
	switch ev.Kind {
	case KindManual:
		if t == nil || t.Manual != nil {
			return true, ""
		}
		return false, "the Pipeline has no `manual` trigger"
	case KindWebhook:
		if t != nil && t.Webhook != nil {
			return true, ""
		}
		return false, "the Pipeline has no `webhook` trigger"
	case KindAgent:
		if t != nil && t.Agent != nil && (t.Agent.Allowed == nil || *t.Agent.Allowed) {
			return true, ""
		}
		return false, "the Pipeline has no enabled `agent` trigger"
	case KindSchedule:
		if t != nil && ev.ScheduleIndex >= 0 && ev.ScheduleIndex < len(t.Schedule) {
			return true, ""
		}
		return false, "no such schedule entry"
	case KindPush:
		if t == nil || t.Push == nil {
			return false, "the Pipeline has no `push` trigger"
		}
		return matchPush(t.Push, ev)
	case KindPullRequest:
		if t == nil || t.PullRequest == nil || ev.PR == nil {
			return false, "the Pipeline has no `pull_request` trigger"
		}
		pr := t.PullRequest
		types := pr.Types
		if len(types) == 0 {
			types = []string{"opened", "synchronized", "reopened"}
		}
		action := ev.PR.Action
		if action == "" {
			action = "opened"
		}
		found := false
		for _, ty := range types {
			found = found || ty == action
		}
		if !found {
			return false, "Pull Request type " + action + " is not listed in `types`"
		}
		if len(pr.Branches) > 0 && !glob.MatchList(pr.Branches, ev.PR.Base) {
			return false, "base branch " + ev.PR.Base + " does not match `branches`"
		}
		return pathsMatch(pr.Paths, nil, ev)
	}
	return false, "unknown event kind " + ev.Kind
}

func matchPush(p *model.PushTrigger, ev Event) (bool, string) {
	if ev.After != "" && strings.Trim(ev.After, "0") == "" {
		return false, "branch deletion never triggers"
	}
	ref := NormalizeRef(ev.Ref)
	branch, tag := BranchName(ref), TagName(ref)
	if branch == "" && tag == "" {
		return false, "unsupported ref " + ev.Ref
	}
	noFilter := len(p.Branches) == 0 && len(p.Tags) == 0
	switch {
	case noFilter:
	case branch != "":
		if len(p.Branches) == 0 || !glob.MatchList(p.Branches, branch) {
			return false, "branch " + branch + " does not match `branches`"
		}
	default:
		if len(p.Tags) == 0 || !glob.MatchList(p.Tags, tag) {
			return false, "tag " + tag + " does not match `tags`"
		}
	}
	if branch != "" {
		return pathsMatch(p.Paths, p.PathsIgnore, ev)
	}
	return true, ""
}

func pathsMatch(paths, ignore []string, ev Event) (bool, string) {
	if len(paths) == 0 && len(ignore) == 0 {
		return true, ""
	}
	if !ev.PathsKnown {
		return true, "path filters assumed to match (no changed paths given)"
	}
	if len(ev.ChangedPaths) > MaxPathsForFilter {
		return true, "more than 3000 changed paths: path filters skipped"
	}
	for _, c := range ev.ChangedPaths {
		if (len(paths) == 0 || glob.MatchList(paths, c)) && (len(ignore) <= 0 || !glob.MatchList(ignore, c)) {
			return true, ""
		}
	}
	return false, "no changed path passes `paths` / `paths_ignore`"
}
