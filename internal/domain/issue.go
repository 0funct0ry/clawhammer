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
	CommentCount int        `json:"comment_count"`
	Reactions    []Reaction `json:"reactions,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ClosedAt     *time.Time `json:"closed_at"`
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
