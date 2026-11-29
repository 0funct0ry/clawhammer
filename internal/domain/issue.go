package domain

import "time"

// Issue states and close reasons (SPEC §9.2).
const (
	IssueOpen   = "open"
	IssueClosed = "closed"

	ReasonCompleted  = "completed"
	ReasonNotPlanned = "not_planned"
	ReasonDuplicate  = "duplicate"
)

// Reactions are the eight emoji allowed on Issues and comments (SPEC §9.2).
var Reactions = []string{"👍", "👎", "😄", "🎉", "😕", "❤️", "🚀", "👀"}

// ValidReaction reports whether e is an allowed reaction.
func ValidReaction(e string) bool {
	for _, r := range Reactions {
		if r == e {
			return true
		}
	}
	return false
}

// Person is a compact reference to a Principal.
type Person struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Kind string `json:"kind"`
}

// Label is a Repository label.
type Label struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
	// OpenIssues counts open Issues and Pull Requests carrying the label; only set by the label list.
	OpenIssues int `json:"open_issues,omitempty"`
	// Inherited marks an Organization label shown on one of its Repositories.
	Inherited bool `json:"inherited,omitempty"`
}

// Milestone groups Issues toward a goal.
type Milestone struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueOn       *time.Time `json:"due_on"`
	State       string     `json:"state"`
	Open        int        `json:"open_issues"`
	Closed      int        `json:"closed_issues"`
}

// Issue is an Issue (or, from M8, a Pull Request sharing its number sequence).
type Issue struct {
	ID           string     `json:"id"`
	RepoID       string     `json:"repo_id"`
	Owner        string     `json:"owner,omitempty"`
	Repo         string     `json:"repo,omitempty"`
	Number       int        `json:"number"`
	Kind         string     `json:"kind"`
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	BodyHTML     string     `json:"body_html,omitempty"`
	State        string     `json:"state"`
	StateReason  string     `json:"state_reason"`
	Author       Person     `json:"author"`
	Labels       []Label    `json:"labels"`
	Assignees    []Person   `json:"assignees"`
	Milestone    *Milestone `json:"milestone"`
	Locked       bool       `json:"locked"`
	LockReason   string     `json:"lock_reason"`
	Pinned       bool       `json:"pinned"`
	CommentCount int        `json:"comment_count"`
	Reactions    []Reaction `json:"reactions,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ClosedAt     *time.Time `json:"closed_at"`
	// Pull is set for kind "pr".
	Pull *PullRequest `json:"pull,omitempty"`
}

// Reaction is a count of one emoji on a subject; Mine is set when the viewer reacted.
type Reaction struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Mine  bool   `json:"mine"`
}

// Comment is a comment or a timeline event on an Issue.
type Comment struct {
	ID        string     `json:"id"`
	IssueID   string     `json:"issue_id"`
	Author    Person     `json:"author"`
	Body      string     `json:"body"`
	BodyHTML  string     `json:"body_html,omitempty"`
	Kind      string     `json:"kind"`
	Event     string     `json:"event,omitempty"`
	Reactions []Reaction `json:"reactions,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	EditedAt  *time.Time `json:"edited_at"`
}

// DefaultLabels is the label set created with every Repository.
var DefaultLabels = []Label{
	{Name: "bug", Color: "d73a4a", Description: "Something isn't working"},
	{Name: "enhancement", Color: "a2eeef", Description: "New feature or request"},
	{Name: "documentation", Color: "0075ca", Description: "Improvements or additions to documentation"},
	{Name: "question", Color: "d876e3", Description: "Further information is requested"},
	{Name: "good first issue", Color: "7057ff", Description: "Good for newcomers"},
	{Name: "help wanted", Color: "008672", Description: "Extra attention is needed"},
	{Name: "duplicate", Color: "cfd3d7", Description: "This issue already exists"},
	{Name: "wontfix", Color: "ffffff", Description: "This will not be worked on"},
}

// Pull Request mergeability values (SPEC §5.2).
const (
	MergeClean    = "clean"
	MergeConflict = "conflict"
	MergeUnknown  = "unknown"
)

// Merge strategies (SPEC §9.3).
const (
	StrategyMerge  = "merge"
	StrategySquash = "squash"
	StrategyRebase = "rebase"
	StrategyFF     = "ff"
)

// MergeStrategies lists every strategy in menu order.
var MergeStrategies = []string{StrategyMerge, StrategySquash, StrategyRebase, StrategyFF}

// ValidStrategy reports whether s names a merge strategy.
func ValidStrategy(s string) bool {
	for _, v := range MergeStrategies {
		if v == s {
			return true
		}
	}
	return false
}

// PullConflict is one path the merge engine could not merge (SPEC §9.5).
type PullConflict struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Base   string `json:"base,omitempty"`
	Ours   string `json:"ours,omitempty"`
	Theirs string `json:"theirs,omitempty"`
}

// PullRequest is the pull-request half of an Issue row of kind "pr".
type PullRequest struct {
	HeadRepoID string `json:"head_repo_id"`
	HeadRef    string `json:"head_ref"`
	HeadSHA    string `json:"head_sha"`
	BaseRef    string `json:"base_ref"`
	BaseSHA    string `json:"base_sha"`
	MergeBase  string `json:"merge_base"`
	IsDraft    bool   `json:"is_draft"`
	// CheckState is the rolled-up commit status of the head (success, failure, pending); empty without checks.
	CheckState        string         `json:"check_state,omitempty"`
	MergedAt          *time.Time     `json:"merged_at"`
	MergedBy          *Person        `json:"merged_by"`
	MergeSHA          string         `json:"merge_sha"`
	MergeStrategy     string         `json:"merge_strategy"`
	AutoMerge         bool           `json:"auto_merge"`
	AutoMergeStrategy string         `json:"auto_merge_strategy,omitempty"`
	Mergeable         string         `json:"mergeable"`
	MergeReason       string         `json:"mergeable_reason,omitempty"`
	Conflicts         []PullConflict `json:"conflicts"`
	// ReviewDecision summarises code review: changes_requested, approved, review_requested or "".
	ReviewDecision string `json:"review_decision"`
}

// PullSettings are a Repository's pull-request settings.
type PullSettings struct {
	MergeStrategies     []string `json:"merge_strategies"`
	DeleteBranchOnMerge bool     `json:"delete_branch_on_merge"`
	// Template is the Pull Request description template edited in settings; empty falls back to .clawhammer/pull_request_template.md.
	Template string `json:"template"`
}

// RepoFeatures are the per-Repository feature switches (all on by default).
type RepoFeatures struct {
	Issues    bool `json:"issues"`
	Pulls     bool `json:"pulls"`
	Releases  bool `json:"releases"`
	Pipelines bool `json:"pipelines"`
}
