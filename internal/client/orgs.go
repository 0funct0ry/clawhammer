package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

type orgResponse struct {
	Org       domain.Org `json:"org"`
	Role      string     `json:"role"`
	CanManage bool       `json:"can_manage"`
	CanCreate bool       `json:"can_create_repo"`
	Members   []domain.OrgMemberRow
	Teams     []*domain.Team
}

func esc(s string) string { return url.PathEscape(s) }

// OrgList lists the Organizations you belong to.
func OrgList(ctx context.Context, hostFlag string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Orgs []domain.Org `json:"orgs"`
	}
	if err := s.Client.Do(ctx, "GET", "/orgs", nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		for _, g := range out.Orgs {
			fmt.Fprintf(w, "%s\t%s\n", g.Slug, g.DisplayName)
		}
	})
}

// OrgCreate creates an Organization.
func OrgCreate(ctx context.Context, hostFlag, slug, name, description string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out orgResponse
	if err := s.Client.Do(ctx, "POST", "/orgs", map[string]any{"slug": slug, "display_name": name, "description": description}, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) { fmt.Fprintf(w, "Created Organization %s\n", out.Org.Slug) })
}

// OrgView prints an Organization with its members and Teams.
func OrgView(ctx context.Context, hostFlag, slug string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var org orgResponse
	if err := s.Client.Do(ctx, "GET", "/orgs/"+esc(slug), nil, &org); err != nil {
		return err
	}
	var m struct {
		Members []domain.OrgMemberRow `json:"members"`
	}
	var t struct {
		Teams []*domain.Team `json:"teams"`
	}
	if err := s.Client.Do(ctx, "GET", "/orgs/"+esc(slug)+"/members", nil, &m); err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "GET", "/orgs/"+esc(slug)+"/teams", nil, &t); err != nil {
		return err
	}
	org.Members, org.Teams = m.Members, t.Teams
	return output.Print(w, o, org, func(w io.Writer) {
		fmt.Fprintf(w, "%s (%s)\n%s\n\nMembers:\n", org.Org.Slug, org.Org.DisplayName, org.Org.Description)
		for _, x := range m.Members {
			fmt.Fprintf(w, "  %s\t%s\n", x.Username, x.Role)
		}
		fmt.Fprintln(w, "Teams:")
		for _, x := range t.Teams {
			fmt.Fprintf(w, "  %s\t%s\n", x.Slug, x.DefaultRole)
		}
	})
}

// OrgMemberSet adds a member or changes their role.
func OrgMemberSet(ctx context.Context, hostFlag, org, user, role string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PUT", "/orgs/"+esc(org)+"/members/"+esc(user), map[string]string{"role": role}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s is now a member of %s\n", user, org)
	return nil
}

// OrgMemberRemove removes a member.
func OrgMemberRemove(ctx context.Context, hostFlag, org, user string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", "/orgs/"+esc(org)+"/members/"+esc(user), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Removed %s from %s\n", user, org)
	return nil
}

// TeamCreate creates a Team.
func TeamCreate(ctx context.Context, hostFlag, org, slug, name, role string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "POST", "/orgs/"+esc(org)+"/teams", map[string]string{"slug": slug, "name": name, "default_role": role}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Created Team %s/%s\n", org, slug)
	return nil
}

// TeamAddMember adds an Organization member to a Team.
func TeamAddMember(ctx context.Context, hostFlag, org, team, user string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PUT", "/orgs/"+esc(org)+"/teams/"+esc(team)+"/members/"+esc(user), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Added %s to %s/%s\n", user, org, team)
	return nil
}

func splitRepo(ref string) (string, string, error) {
	p := strings.SplitN(ref, "/", 2)
	if len(p) != 2 || p[0] == "" || p[1] == "" {
		return "", "", fmt.Errorf("expected <owner>/<repo>, got %q", ref)
	}
	return p[0], p[1], nil
}

// CollaboratorSet grants a user a role on a Repository.
func CollaboratorSet(ctx context.Context, hostFlag, ref, user, role string, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PUT", "/repos/"+esc(owner)+"/"+esc(name)+"/collaborators/"+esc(user), map[string]string{"role": role}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s now has %s access to %s\n", user, role, ref)
	return nil
}

// CollaboratorRemove revokes a user's direct grant.
func CollaboratorRemove(ctx context.Context, hostFlag, ref, user string, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", "/repos/"+esc(owner)+"/"+esc(name)+"/collaborators/"+esc(user), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Removed %s from %s\n", user, ref)
	return nil
}

// ProtectionRule mirrors one protection rule of the API.
type ProtectionRule struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	Rules   struct {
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
		Bypass                 []string `json:"bypass"`
	} `json:"rules"`
}

// ProtectAdd creates a protection rule; rules is the JSON rules object.
func ProtectAdd(ctx context.Context, hostFlag, ref, kind, pattern string, rules map[string]any, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	body := map[string]any{"kind": kind, "pattern": pattern, "rules": rules}
	if err := s.Client.Do(ctx, "POST", "/repos/"+esc(owner)+"/"+esc(name)+"/protection", body, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "protected %s %s in %s\n", kind, pattern, ref)
	return nil
}

func protectList(ctx context.Context, s *Session, owner, name string) ([]ProtectionRule, error) {
	var out struct {
		Rules []ProtectionRule `json:"rules"`
	}
	if err := s.Client.Do(ctx, "GET", "/repos/"+esc(owner)+"/"+esc(name)+"/protection", nil, &out); err != nil {
		return nil, err
	}
	return out.Rules, nil
}

// ProtectList prints a Repository's protection rules.
func ProtectList(ctx context.Context, hostFlag, ref string, oo output.Options, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	rs, err := protectList(ctx, s, owner, name)
	if err != nil {
		return err
	}
	return output.Print(w, oo, rs, func(w io.Writer) {
		if len(rs) == 0 {
			fmt.Fprintln(w, "no protection rules")
		}
		for _, r := range rs {
			var on []string
			add := func(b bool, s string) {
				if b {
					on = append(on, s)
				}
			}
			add(r.Rules.RequirePR, "require-pr")
			add(r.Rules.BlockForcePush, "no-force-push")
			add(r.Rules.BlockDeletion, "no-delete")
			add(r.Rules.RequireSignedCommits, "signed")
			add(r.Rules.RequireLinearHistory, "linear")
			if r.Rules.RequiredApprovals > 0 {
				on = append(on, fmt.Sprintf("approvals=%d", r.Rules.RequiredApprovals))
			}
			fmt.Fprintf(w, "%-6s %-24s %s\n", r.Kind, r.Pattern, strings.Join(on, " "))
		}
	})
}

// ProtectRemove deletes the rule with the given kind and pattern.
func ProtectRemove(ctx context.Context, hostFlag, ref, kind, pattern string, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	rs, err := protectList(ctx, s, owner, name)
	if err != nil {
		return err
	}
	for _, r := range rs {
		if r.Kind == kind && r.Pattern == pattern {
			if err := s.Client.Do(ctx, "DELETE", "/repos/"+esc(owner)+"/"+esc(name)+"/protection/"+esc(r.ID), nil, nil); err != nil {
				return err
			}
			fmt.Fprintf(w, "removed protection of %s %s in %s\n", kind, pattern, ref)
			return nil
		}
	}
	return fmt.Errorf("no %s protection rule for %q in %s", kind, pattern, ref)
}
