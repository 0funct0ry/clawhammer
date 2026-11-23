package domain

import (
	"path"
	"strings"
	"time"
)

// ProtectionRules is the rule set of one protection rule (SPEC §10.1).
type ProtectionRules struct {
	BlockForcePush         bool     `json:"block_force_push"`
	BlockDeletion          bool     `json:"block_deletion"`
	RequirePR              bool     `json:"require_pr"`
	RequiredApprovals      int      `json:"required_approvals"`
	RequireHumanApproval   bool     `json:"require_human_approval"`
	DismissStaleApprovals  bool     `json:"dismiss_stale_approvals"`
	RequireCodeownerReview bool     `json:"require_codeowner_review"`
	RequiredChecks         []string `json:"required_checks"`
	RequireSignedCommits   bool     `json:"require_signed_commits"`
	RequireLinearHistory   bool     `json:"require_linear_history"`
	// Bypass lists User/Team slugs ("alice", "org/team") allowed to bypass. Agents never bypass.
	Bypass []string `json:"bypass"`
}

// ProtectionRule matches branches or tags by glob and carries rules.
type ProtectionRule struct {
	ID        string          `json:"id"`
	RepoID    string          `json:"-"`
	Kind      string          `json:"kind"` // branch | tag
	Pattern   string          `json:"pattern"`
	Rules     ProtectionRules `json:"rules"`
	Priority  int             `json:"priority"`
	CreatedAt time.Time       `json:"created_at"`
}

// GlobMatch reports whether name matches a protection pattern. '*' matches within a path
// segment, '**' across segments.
func GlobMatch(pattern, name string) bool {
	if strings.Contains(pattern, "**") {
		parts := strings.SplitN(pattern, "**", 2)
		return strings.HasPrefix(name, parts[0]) && globTail(parts[1], name[len(parts[0]):])
	}
	ok, _ := path.Match(pattern, name)
	return ok
}

func globTail(tail, rest string) bool {
	if tail == "" {
		return true
	}
	for i := 0; i <= len(rest); i++ {
		if GlobMatch(tail, rest[i:]) {
			return true
		}
	}
	return false
}

// MergeRules combines matching rules, strictest wins: OR for flags, max for counts, union for lists.
func MergeRules(rs []ProtectionRules) ProtectionRules {
	var o ProtectionRules
	seenC, seenB := map[string]bool{}, map[string]bool{}
	for _, r := range rs {
		o.BlockForcePush = o.BlockForcePush || r.BlockForcePush
		o.BlockDeletion = o.BlockDeletion || r.BlockDeletion
		o.RequirePR = o.RequirePR || r.RequirePR
		o.RequireHumanApproval = o.RequireHumanApproval || r.RequireHumanApproval
		o.DismissStaleApprovals = o.DismissStaleApprovals || r.DismissStaleApprovals
		o.RequireCodeownerReview = o.RequireCodeownerReview || r.RequireCodeownerReview
		o.RequireSignedCommits = o.RequireSignedCommits || r.RequireSignedCommits
		o.RequireLinearHistory = o.RequireLinearHistory || r.RequireLinearHistory
		if r.RequiredApprovals > o.RequiredApprovals {
			o.RequiredApprovals = r.RequiredApprovals
		}
		for _, c := range r.RequiredChecks {
			if !seenC[c] {
				seenC[c] = true
				o.RequiredChecks = append(o.RequiredChecks, c)
			}
		}
		for _, b := range r.Bypass {
			if !seenB[b] {
				seenB[b] = true
				o.Bypass = append(o.Bypass, b)
			}
		}
	}
	return o
}

// Validate checks a rule before it is stored.
func (p *ProtectionRule) Validate() error {
	p.Pattern = strings.TrimSpace(p.Pattern)
	if p.Pattern == "" || len(p.Pattern) > 200 {
		return Err(ErrInvalid, "protection.invalid_pattern", "enter a branch or tag pattern such as main or release/*")
	}
	if p.Kind != "branch" && p.Kind != "tag" {
		return Err(ErrInvalid, "protection.invalid_kind", "kind must be branch or tag")
	}
	if p.Rules.RequiredApprovals < 0 || p.Rules.RequiredApprovals > 20 {
		return Err(ErrInvalid, "protection.invalid_approvals", "required approvals must be between 0 and 20")
	}
	return nil
}

// GPGKey is an OpenPGP public key a User uses to sign commits.
type GPGKey struct {
	ID        string    `json:"id"`
	UserID    string    `json:"-"`
	KeyID     string    `json:"key_id"`
	Armored   string    `json:"armored,omitempty"`
	Emails    []string  `json:"emails"`
	CreatedAt time.Time `json:"created_at"`
}
