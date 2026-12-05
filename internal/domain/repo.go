package domain

import (
	"regexp"
	"strings"
	"time"
)

// Repository visibilities (SPEC §6.3). "internal" arrives in M6.
const (
	VisPublic   = "public"
	VisInternal = "internal"
	VisPrivate  = "private"
)

// Owner kinds of a Repository.
const (
	OwnerUser = "user"
	OwnerOrg  = "org"
)

// Repo is a Repository row joined with its Owner's slug.
type Repo struct {
	ID            string `json:"id"`
	OwnerKind     string `json:"owner_kind"`
	OwnerID       string `json:"owner_id"`
	Owner         string `json:"owner"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Visibility    string `json:"visibility"`
	DefaultBranch string `json:"default_branch"`
	IsArchived    bool   `json:"is_archived"`
	IsTemplate    bool   `json:"is_template"`
	// IsMirror is set while the Repository has a pull Mirror (read-only, M18); MigrationState is
	// none|migrating|failed while a migration owns the Repository.
	IsMirror       bool       `json:"is_mirror"`
	MigrationState string     `json:"migration_state,omitempty"`
	ForkedFromID   string     `json:"forked_from_id,omitempty"`
	TemplateFromID string     `json:"template_from_id,omitempty"`
	ArchivedAt     *time.Time `json:"archived_at,omitempty"`
	SizeBytes      int64      `json:"size_bytes"`
	Empty          bool       `json:"empty"`
	PushedAt       *time.Time `json:"pushed_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

var repoNameRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

// ValidateRepoName checks Repository naming rules.
func ValidateRepoName(n string) error {
	if !repoNameRE.MatchString(n) || n == "." || n == ".." || strings.HasSuffix(strings.ToLower(n), ".git") || strings.HasPrefix(n, ".") {
		return Err(ErrInvalid, "repo.invalid_name", "Repository names use letters, digits, '.', '-' and '_' (up to 100 chars), cannot start with '.' or end in .git")
	}
	return nil
}

// Token kinds and PAT scopes (SPEC §6.4).
const (
	TokenPAT = "pat"

	ScopeRepoRead     = "repo:read"
	ScopeRepoWrite    = "repo:write"
	ScopeRepoAdmin    = "repo:admin"
	ScopeIssuesWrite  = "issues:write"
	ScopePipelines    = "pipelines:write"
	ScopeSecretsWrite = "secrets:write"
	ScopeOrgAdmin     = "org:admin"
	ScopeAdmin        = "admin"
	ScopeMCP          = "mcp"
	ScopeEvents       = "events:read"
	ScopeWebhooks     = "webhooks:write"
)

// AllScopes lists every PAT scope in display order.
var AllScopes = []string{ScopeRepoRead, ScopeRepoWrite, ScopeRepoAdmin, ScopeIssuesWrite, ScopePipelines, ScopeSecretsWrite, ScopeOrgAdmin, ScopeAdmin, ScopeMCP, ScopeEvents, ScopeWebhooks}

// Token is a stored credential (never includes the secret).
type Token struct {
	ID          string     `json:"id"`
	PrincipalID string     `json:"-"`
	Kind        string     `json:"kind"`
	Name        string     `json:"name"`
	Prefix      string     `json:"prefix"`
	Scopes      []string   `json:"scopes"`
	RepoIDs     []string   `json:"repo_ids"`
	ExpiresAt   *time.Time `json:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// HasScope reports whether the token grants scope (repo:admin implies write and read; repo:write implies read).
func (t *Token) HasScope(scope string) bool {
	for _, s := range t.Scopes {
		if s == scope || s == ScopeAdmin {
			return true
		}
		if scope == ScopeRepoRead && (s == ScopeRepoWrite || s == ScopeRepoAdmin) {
			return true
		}
		if scope == ScopeRepoWrite && s == ScopeRepoAdmin {
			return true
		}
	}
	return false
}

// AllowsRepo reports whether the token may be used on the Repository.
func (t *Token) AllowsRepo(repoID string) bool {
	if len(t.RepoIDs) == 0 {
		return true
	}
	for _, id := range t.RepoIDs {
		if id == repoID {
			return true
		}
	}
	return false
}

// SSHKey is a stored SSH public key: a User's key (PrincipalID set) or a deploy key
// bound to one Repository (RepoID set). Deploy keys are read-only unless ReadOnly is false.
type SSHKey struct {
	ID          string     `json:"id"`
	PrincipalID string     `json:"-"`
	RepoID      string     `json:"-"`
	Title       string     `json:"title"`
	Fingerprint string     `json:"fingerprint"`
	PublicKey   string     `json:"public_key"`
	KeyType     string     `json:"key_type"`
	ReadOnly    bool       `json:"read_only"`
	CreatedBy   string     `json:"-"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// IsDeploy reports whether the key is a per-Repository deploy key.
func (k *SSHKey) IsDeploy() bool { return k.RepoID != "" }

// Repository roles (SPEC §6.2) ordered by strength.
const (
	RoleRead  = "read"
	RoleWrite = "write"
	RoleAdmin = "admin"
)

// Organization roles.
const (
	OrgOwner  = "owner"
	OrgMember = "member"
)

// Org is an Organization.
type Org struct {
	ID           string `json:"id"`
	Slug         string `json:"slug"`
	DisplayName  string `json:"display_name"`
	Description  string `json:"description"`
	MemberCreate bool   `json:"member_create"`
	// AgentsEnabled is the Organization-level Agent switch (default on once the site switch is on).
	AgentsEnabled bool      `json:"agents_enabled"`
	Website       string    `json:"website"`
	Location      string    `json:"location"`
	HasAvatar     bool      `json:"has_avatar"`
	CreatedAt     time.Time `json:"created_at"`
}

// OrgMemberRow is an Organization member.
type OrgMemberRow struct {
	UserID      string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

// Team is a group of Organization members.
type Team struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	DefaultRole string    `json:"default_role"`
	CreatedAt   time.Time `json:"created_at"`
}

// Grant is one row of repo_access resolved for display.
type Grant struct {
	SubjectKind string `json:"subject_kind"` // principal | team
	SubjectID   string `json:"subject_id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Role        string `json:"role"`
}

// ReadOnlyErr is the error that makes the Repository refuse writes: it is a pull Mirror
// (`repo.mirror_readonly`) or a migration is still filling it (`repo.migrating`). nil otherwise.
func (r *Repo) ReadOnlyErr() error {
	switch {
	case r.IsMirror:
		return Err(ErrConflict, "repo.mirror_readonly", "this Repository is a Mirror and is read-only; convert it to a regular Repository to push")
	case r.MigrationState != "" && r.MigrationState != "none":
		return Err(ErrConflict, "repo.migrating", "this Repository is still being migrated")
	}
	return nil
}
