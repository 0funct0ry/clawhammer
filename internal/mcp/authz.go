package mcp

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
)

// scopeErr is the REST `auth.scope` denial (same rule code and wording).
func scopeErr(scope, repoID string) error {
	m := "this token needs the " + scope + " scope"
	if repoID != "" {
		m += " for this Repository"
	}
	return domain.Err(domain.ErrDenied, "auth.scope", m)
}

// checkScope mirrors the REST handlers' scopeOK: the token needs the scope
// and, when repoID is set, the Repository must be in its allow-list.
func (p Principal) checkScope(scope, repoID string) error {
	return p.checkAny([]string{scope}, repoID)
}

// checkAny is checkScope for operations that accept any of several scopes
// (REST's issuesWrite: issues:write or repo:write). The error names the first.
func (p Principal) checkAny(scopes []string, repoID string) error {
	t := p.Token
	if hasAny(t, scopes) && (repoID == "" || t.AllowsRepo(repoID)) {
		return nil
	}
	return scopeErr(scopes[0], repoID)
}

// repoFor resolves a Repository the way REST does: Get (private Repositories
// the caller cannot read answer not_found), then the token scope check.
func (e *Env) repoFor(ctx context.Context, p Principal, owner, name string, scopes ...string) (*domain.Repo, error) {
	r, err := e.Repos.Get(ctx, p.User, owner, name)
	if err != nil {
		return nil, err
	}
	if err := p.checkAny(scopes, r.ID); err != nil {
		return nil, err
	}
	return r, nil
}

// viewFor is repoFor (repo:read) plus the browse view.
func (e *Env) viewFor(ctx context.Context, p Principal, owner, name string) (*browse.View, *domain.Repo, error) {
	r, err := e.repoFor(ctx, p, owner, name, domain.ScopeRepoRead)
	if err != nil {
		return nil, nil, err
	}
	return e.Browse.Open(r), r, nil
}

// RepoArgs are the arguments every repository tool shares.
type RepoArgs struct {
	Owner string `json:"owner" jsonschema:"Repository owner (user or Organization slug)"`
	Repo  string `json:"repo" jsonschema:"Repository name"`
}

// restRest joins an optional ref and path into the browse service's ref/path form.
func restRest(r *domain.Repo, ref, path string) string {
	if ref == "" {
		ref = r.DefaultBranch
	}
	if path == "" {
		return ref
	}
	return ref + "/" + path
}

// featureRepo is repoFor plus REST's featureGate: a Repository with the feature
// ("issues" or "pulls") switched off answers 404 feature.disabled.
func (e *Env) featureRepo(ctx context.Context, p Principal, owner, name, feature string, scopes ...string) (*domain.Repo, error) {
	r, err := e.Repos.Get(ctx, p.User, owner, name)
	if err != nil {
		return nil, err
	}
	if f, err := e.Repos.Features(ctx, r); err == nil && ((feature == "issues" && !f.Issues) || (feature == "pulls" && !f.Pulls)) {
		return nil, domain.Err(domain.ErrNotFound, "feature.disabled", feature+" are switched off for this Repository")
	}
	if err := p.checkAny(scopes, r.ID); err != nil {
		return nil, err
	}
	return r, nil
}

// pipelineWrite are the scopes REST's runsScopeOK accepts for starting and cancelling Runs.
var pipelineWrite = []string{domain.ScopePipelines, domain.ScopeRepoWrite}

// runsRepo mirrors REST's runsRepo: Get, repo:read, and the Pipelines switch
// (a Repository with Pipelines off answers repo.not_found, as REST does).
func (e *Env) runsRepo(ctx context.Context, p Principal, owner, name string) (*domain.Repo, error) {
	r, err := e.repoFor(ctx, p, owner, name, domain.ScopeRepoRead)
	if err != nil {
		return nil, err
	}
	if f, err := e.Repos.Features(ctx, r); err != nil || !f.Pipelines {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "no such repository")
	}
	return r, nil
}

// runsWriteRepo mirrors REST's runsWrite: runsRepo, pipelines:write or repo:write,
// Repository write access and not archived.
func (e *Env) runsWriteRepo(ctx context.Context, p Principal, owner, name string) (*domain.Repo, error) {
	r, err := e.runsRepo(ctx, p, owner, name)
	if err != nil {
		return nil, err
	}
	if err := p.checkAny(pipelineWrite, r.ID); err != nil {
		return nil, err
	}
	if !e.Repos.Access.Can(ctx, p.User, r, access.Write) {
		return nil, domain.Err(domain.ErrDenied, "access.denied", "write access is required")
	}
	if r.IsArchived {
		return nil, domain.Err(domain.ErrConflict, "repo.archived", "this Repository is archived")
	}
	return r, nil
}
