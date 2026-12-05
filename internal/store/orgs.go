package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const orgSelect = `SELECT id, slug, display_name, description, settings, website, location, avatar_blob IS NOT NULL, created_at FROM orgs`

func scanOrg(r interface{ Scan(...any) error }) (*domain.Org, error) {
	var o domain.Org
	var settings string
	var created Time
	if err := r.Scan(&o.ID, &o.Slug, &o.DisplayName, &o.Description, &settings, &o.Website, &o.Location, &o.HasAvatar, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "org.not_found", "organization not found")
		}
		return nil, err
	}
	o.CreatedAt = created.T
	o.MemberCreate = true
	o.AgentsEnabled = true
	var m struct {
		MemberCreate  *bool `json:"member_create"`
		AgentsEnabled *bool `json:"agents_enabled"`
	}
	if json.Unmarshal([]byte(settings), &m) == nil {
		if m.MemberCreate != nil {
			o.MemberCreate = *m.MemberCreate
		}
		if m.AgentsEnabled != nil {
			o.AgentsEnabled = *m.AgentsEnabled
		}
	}
	return &o, nil
}

// SlugInUse reports whether a slug is taken by a user, an Organization or a live redirect.
func (q *Q) SlugInUse(ctx context.Context, slug string, now time.Time) (bool, error) {
	var n int
	err := q.row(ctx, `SELECT (SELECT COUNT(*) FROM principals WHERE slug = ?) + (SELECT COUNT(*) FROM orgs WHERE slug = ?)
 + (SELECT COUNT(*) FROM slug_redirects WHERE slug = ? AND expires_at > ?)`, slug, slug, slug, q.ts(now)).Scan(&n)
	return n > 0, err
}

// CreateOrg inserts an Organization with its first owner.
func (q *Q) CreateOrg(ctx context.Context, o *domain.Org, ownerID string, now time.Time) error {
	settings, _ := json.Marshal(map[string]bool{"member_create": o.MemberCreate, "agents_enabled": o.AgentsEnabled})
	if _, err := q.exec(ctx, `INSERT INTO orgs (id, slug, display_name, description, settings, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		o.ID, o.Slug, o.DisplayName, o.Description, string(settings), q.ts(now)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return err
	}
	return q.SetOrgMember(ctx, o.ID, ownerID, domain.OrgOwner, now)
}

// OrgBySlug loads an Organization.
func (q *Q) OrgBySlug(ctx context.Context, slug string) (*domain.Org, error) {
	return scanOrg(q.row(ctx, orgSelect+` WHERE slug = ?`, slug))
}

// OrgByID loads an Organization.
func (q *Q) OrgByID(ctx context.Context, id string) (*domain.Org, error) {
	return scanOrg(q.row(ctx, orgSelect+` WHERE id = ?`, id))
}

// UpdateOrg changes display fields and settings.
func (q *Q) UpdateOrg(ctx context.Context, o *domain.Org) error {
	settings, _ := json.Marshal(map[string]bool{"member_create": o.MemberCreate, "agents_enabled": o.AgentsEnabled})
	_, err := q.exec(ctx, `UPDATE orgs SET display_name = ?, description = ?, settings = ?, website = ?, location = ? WHERE id = ?`,
		o.DisplayName, o.Description, string(settings), o.Website, o.Location, o.ID)
	return err
}

// RenameOrg changes the slug and leaves a redirect from the old one.
func (q *Q) RenameOrg(ctx context.Context, id, oldSlug, newSlug string, redirectUntil time.Time) error {
	if _, err := q.exec(ctx, `UPDATE orgs SET slug = ? WHERE id = ?`, newSlug, id); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return err
	}
	return q.AddSlugRedirect(ctx, oldSlug, domain.OwnerOrg, id, redirectUntil)
}

// DeleteOrg removes an Organization (callers check it holds no Repositories).
func (q *Q) DeleteOrg(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM orgs WHERE id = ?`, id)
	return err
}

// ListOrgsForUser lists Organizations the user belongs to.
func (q *Q) ListOrgsForUser(ctx context.Context, userID string) ([]*domain.Org, error) {
	rows, err := q.rows(ctx, orgSelect+` WHERE id IN (SELECT org_id FROM org_members WHERE principal_id = ?) ORDER BY slug`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Org
	for rows.Next() {
		o, err := scanOrg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// ListOrgs lists every Organization.
func (q *Q) ListOrgs(ctx context.Context) ([]*domain.Org, error) {
	rows, err := q.rows(ctx, orgSelect+` ORDER BY slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Org
	for rows.Next() {
		o, err := scanOrg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// SetOrgMember adds a member or changes their role.
func (q *Q) SetOrgMember(ctx context.Context, orgID, userID, role string, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO org_members (org_id, principal_id, role, created_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (org_id, principal_id) DO UPDATE SET role = excluded.role`, orgID, userID, role, q.ts(now))
	return err
}

// RemoveOrgMember removes a member and their Team memberships in the Organization.
func (q *Q) RemoveOrgMember(ctx context.Context, orgID, userID string) error {
	if _, err := q.exec(ctx, `DELETE FROM team_members WHERE principal_id = ? AND team_id IN (SELECT id FROM teams WHERE org_id = ?)`, userID, orgID); err != nil {
		return err
	}
	if _, err := q.exec(ctx, `DELETE FROM repo_access WHERE subject_kind = 'principal' AND subject_id = ? AND repo_id IN
 (SELECT id FROM repos WHERE owner_kind = 'org' AND owner_id = ?)`, userID, orgID); err != nil {
		return err
	}
	_, err := q.exec(ctx, `DELETE FROM org_members WHERE org_id = ? AND principal_id = ?`, orgID, userID)
	return err
}

// OrgRole returns a user's role in an Organization ("" when not a member).
func (q *Q) OrgRole(ctx context.Context, orgID, userID string) (string, error) {
	var role string
	err := q.row(ctx, `SELECT role FROM org_members WHERE org_id = ? AND principal_id = ?`, orgID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return role, err
}

// CountOrgOwners counts the owners of an Organization.
func (q *Q) CountOrgOwners(ctx context.Context, orgID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM org_members WHERE org_id = ? AND role = 'owner'`, orgID).Scan(&n)
	return n, err
}

// ListOrgMembers lists members with their roles.
func (q *Q) ListOrgMembers(ctx context.Context, orgID string) ([]domain.OrgMemberRow, error) {
	rows, err := q.rows(ctx, `SELECT p.id, p.slug, p.display_name, m.role FROM org_members m JOIN principals p ON p.id = m.principal_id
 WHERE m.org_id = ? ORDER BY m.role DESC, p.slug`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.OrgMemberRow
	for rows.Next() {
		var m domain.OrgMemberRow
		if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName, &m.Role); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountOrgRepos counts Repositories (soft-deleted ones count until purged) of an Organization.
func (q *Q) CountOrgRepos(ctx context.Context, orgID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM repos WHERE owner_kind = 'org' AND owner_id = ?`, orgID).Scan(&n)
	return n, err
}

// ---- teams ----

const teamSelect = `SELECT id, org_id, slug, name, default_role, created_at FROM teams`

func scanTeam(r interface{ Scan(...any) error }) (*domain.Team, error) {
	var t domain.Team
	var created Time
	if err := r.Scan(&t.ID, &t.OrgID, &t.Slug, &t.Name, &t.DefaultRole, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "team.not_found", "team not found")
		}
		return nil, err
	}
	t.CreatedAt = created.T
	return &t, nil
}

// CreateTeam inserts a Team.
func (q *Q) CreateTeam(ctx context.Context, t *domain.Team, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO teams (id, org_id, slug, name, default_role, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.OrgID, t.Slug, t.Name, t.DefaultRole, q.ts(now))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "team.exists", "a team with that name already exists")
	}
	return err
}

// TeamBySlug loads a Team of an Organization.
func (q *Q) TeamBySlug(ctx context.Context, orgID, slug string) (*domain.Team, error) {
	return scanTeam(q.row(ctx, teamSelect+` WHERE org_id = ? AND slug = ?`, orgID, slug))
}

// ListTeams lists the Teams of an Organization.
func (q *Q) ListTeams(ctx context.Context, orgID string) ([]*domain.Team, error) {
	rows, err := q.rows(ctx, teamSelect+` WHERE org_id = ? ORDER BY slug`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Team
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DeleteTeam removes a Team, its members and grants.
func (q *Q) DeleteTeam(ctx context.Context, id string) error {
	if _, err := q.exec(ctx, `DELETE FROM repo_access WHERE subject_kind = 'team' AND subject_id = ?`, id); err != nil {
		return err
	}
	_, err := q.exec(ctx, `DELETE FROM teams WHERE id = ?`, id)
	return err
}

// AddTeamMember adds a user to a Team (idempotent).
func (q *Q) AddTeamMember(ctx context.Context, teamID, userID string) error {
	_, err := q.exec(ctx, `INSERT INTO team_members (team_id, principal_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, teamID, userID)
	return err
}

// RemoveTeamMember removes a user from a Team.
func (q *Q) RemoveTeamMember(ctx context.Context, teamID, userID string) error {
	_, err := q.exec(ctx, `DELETE FROM team_members WHERE team_id = ? AND principal_id = ?`, teamID, userID)
	return err
}

// ListTeamMembers lists a Team's members.
func (q *Q) ListTeamMembers(ctx context.Context, teamID string) ([]domain.OrgMemberRow, error) {
	rows, err := q.rows(ctx, `SELECT p.id, p.slug, p.display_name FROM team_members m JOIN principals p ON p.id = m.principal_id
 WHERE m.team_id = ? ORDER BY p.slug`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.OrgMemberRow
	for rows.Next() {
		var m domain.OrgMemberRow
		if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ---- repo_access ----

// SetGrant creates or changes a direct or Team grant on a Repository.
func (q *Q) SetGrant(ctx context.Context, repoID, kind, subjectID, role string) error {
	_, err := q.exec(ctx, `INSERT INTO repo_access (repo_id, subject_kind, subject_id, role) VALUES (?, ?, ?, ?)
 ON CONFLICT (repo_id, subject_kind, subject_id) DO UPDATE SET role = excluded.role`, repoID, kind, subjectID, role)
	return err
}

// DeleteGrant removes a grant.
func (q *Q) DeleteGrant(ctx context.Context, repoID, kind, subjectID string) error {
	_, err := q.exec(ctx, `DELETE FROM repo_access WHERE repo_id = ? AND subject_kind = ? AND subject_id = ?`, repoID, kind, subjectID)
	return err
}

// ListGrants lists grants on a Repository with subject names.
func (q *Q) ListGrants(ctx context.Context, repoID string) ([]domain.Grant, error) {
	rows, err := q.rows(ctx, `SELECT a.subject_kind, a.subject_id, COALESCE(p.slug, t.slug, ''), COALESCE(p.display_name, t.name, ''), a.role
 FROM repo_access a LEFT JOIN principals p ON a.subject_kind = 'principal' AND p.id = a.subject_id
 LEFT JOIN teams t ON a.subject_kind = 'team' AND t.id = a.subject_id
 WHERE a.repo_id = ? ORDER BY a.subject_kind DESC, 3`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Grant
	for rows.Next() {
		var g domain.Grant
		if err := rows.Scan(&g.SubjectKind, &g.SubjectID, &g.Slug, &g.Name, &g.Role); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// GrantRoles returns the direct grant and all Team grants that apply to userID on repoID.
func (q *Q) GrantRoles(ctx context.Context, repoID, userID string) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT a.role FROM repo_access a WHERE a.repo_id = ? AND (
   (a.subject_kind = 'principal' AND a.subject_id = ?) OR
   (a.subject_kind = 'team' AND a.subject_id IN (SELECT team_id FROM team_members WHERE principal_id = ?)))`, repoID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- redirects ----

// AddSlugRedirect records that an old Owner slug redirects to an Owner until the time.
func (q *Q) AddSlugRedirect(ctx context.Context, slug, kind, ownerID string, until time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO slug_redirects (slug, owner_kind, owner_id, expires_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (slug) DO UPDATE SET owner_kind = excluded.owner_kind, owner_id = excluded.owner_id, expires_at = excluded.expires_at`,
		slug, kind, ownerID, q.ts(until))
	return err
}

// SlugRedirect resolves a live Owner redirect.
func (q *Q) SlugRedirect(ctx context.Context, slug string, now time.Time) (kind, ownerID string, ok bool, err error) {
	err = q.row(ctx, `SELECT owner_kind, owner_id FROM slug_redirects WHERE slug = ? AND expires_at > ?`, slug, q.ts(now)).Scan(&kind, &ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	return kind, ownerID, err == nil, err
}

// AddRepoRedirect records that an old owner/name pair redirects to a Repository.
func (q *Q) AddRepoRedirect(ctx context.Context, ownerSlug, name, repoID string, until time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO repo_redirects (owner_slug, name, repo_id, expires_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (owner_slug, name) DO UPDATE SET repo_id = excluded.repo_id, expires_at = excluded.expires_at`,
		ownerSlug, lower(name), repoID, q.ts(until))
	return err
}

// RepoRedirect resolves a live Repository redirect to its ID.
func (q *Q) RepoRedirect(ctx context.Context, ownerSlug, name string, now time.Time) (string, bool, error) {
	var id string
	err := q.row(ctx, `SELECT repo_id FROM repo_redirects WHERE owner_slug = ? AND name = ? AND expires_at > ?`, ownerSlug, lower(name), q.ts(now)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

// MoveRepo changes a Repository's Owner and name.
func (q *Q) MoveRepo(ctx context.Context, id, ownerKind, ownerID, name string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repos SET owner_kind = ?, owner_id = ?, name = ?, updated_at = ? WHERE id = ?`, ownerKind, ownerID, name, q.ts(now), id)
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "repo.exists", "a Repository with that name already exists")
	}
	return err
}

// RenameUser changes a user's slug and leaves a redirect from the old one.
func (q *Q) RenameUser(ctx context.Context, id, oldSlug, newSlug string, until time.Time) error {
	if _, err := q.exec(ctx, `UPDATE principals SET slug = ? WHERE id = ?`, newSlug, id); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return err
	}
	return q.AddSlugRedirect(ctx, oldSlug, domain.OwnerUser, id, until)
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// ClearGrants removes every direct and Team grant on a Repository.
func (q *Q) ClearGrants(ctx context.Context, repoID string) (int64, error) {
	res, err := q.exec(ctx, `DELETE FROM repo_access WHERE repo_id = ?`, repoID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SearchUsers returns up to limit enabled users whose username or display name starts with prefix
// (case-insensitive), username matches first.
func (q *Q) SearchUsers(ctx context.Context, prefix string, limit int) ([]domain.OrgMemberRow, error) {
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(prefix)) + "%"
	rows, err := q.rows(ctx, `SELECT p.id, p.slug, p.display_name FROM principals p JOIN users u ON u.principal_id = p.id
 WHERE p.disabled_at IS NULL AND (lower(p.slug) LIKE ? ESCAPE '\' OR lower(p.display_name) LIKE ? ESCAPE '\')
 ORDER BY CASE WHEN lower(p.slug) LIKE ? ESCAPE '\' THEN 0 ELSE 1 END, p.slug LIMIT ?`, esc, esc, esc, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.OrgMemberRow
	for rows.Next() {
		var m domain.OrgMemberRow
		if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// DeleteRepo removes a Repository row; dependent rows cascade.
func (q *Q) DeleteRepo(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM repos WHERE id = ?`, id)
	return err
}

// SetOrgAvatar stores an Organization avatar as a data URL ("" clears it).
func (q *Q) SetOrgAvatar(ctx context.Context, id, dataURL string) error {
	var v any
	if dataURL != "" {
		v = dataURL
	}
	_, err := q.exec(ctx, `UPDATE orgs SET avatar_blob = ? WHERE id = ?`, v, id)
	return err
}
