package mcp

import (
	"context"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
)

// leaseWriteScopes mirror REST's Lease routes, which need repo:write.
var leaseWriteScopes = []string{domain.ScopeRepoWrite}

func leasesOn(e *Env) bool { return e.Agents && e.Leases != nil }

type leaseView struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Target     string     `json:"target"`
	Holder     string     `json:"holder"`
	Purpose    string     `json:"purpose,omitempty"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Renewals   int        `json:"renewals"`
	ReleasedAt *time.Time `json:"released_at,omitempty"`
	Reason     string     `json:"released_reason,omitempty"`
}

func toLeaseView(l *domain.Lease) leaseView {
	return leaseView{ID: l.ID, Kind: l.TargetKind, Target: l.Target, Holder: l.Holder, Purpose: l.Purpose,
		ExpiresAt: l.ExpiresAt, Renewals: l.RenewCount, ReleasedAt: l.ReleasedAt, Reason: l.ReleasedReason}
}

func parseTTL(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, domain.Err(domain.ErrInvalid, lease.RuleTTL, "ttl must be a duration such as 30m or 2h")
	}
	return d, nil
}

type leaseClaimArgs struct {
	RepoArgs
	Kind    string `json:"kind" jsonschema:"issue, branch or path"`
	Target  string `json:"target" jsonschema:"Issue number (42 or #42), branch name, or path glob such as internal/retry/**"`
	Purpose string `json:"purpose,omitempty" jsonschema:"why you hold it"`
	TTL     string `json:"ttl,omitempty" jsonschema:"duration such as 30m (default agents.default_lease_ttl, max agents.max_lease_ttl)"`
}

func leaseClaim() *Tool {
	return &Tool{
		Name: "lease_claim", Group: GroupAgents, Title: "Claim a Lease",
		Description: "Claim a time-bounded lock on an Issue, branch or path glob. Fails with lease.conflict, naming the holder and expiry, when another Principal holds an overlapping Lease.",
		RESTOp:      "POST /repos/{owner}/{name}/leases", Scopes: leaseWriteScopes,
		Feature: leasesOn, Args: leaseClaimArgs{}, View: leaseView{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a leaseClaimArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			ttl, err := parseTTL(a.TTL)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, leaseWriteScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			l, err := c.Env.Leases.Claim(ctx, c.P.User, r, lease.ClaimInput{Kind: a.Kind, Target: a.Target, Purpose: a.Purpose, TTL: ttl})
			if err != nil {
				return nil, err
			}
			return toLeaseView(l), nil
		},
	}
}

type leaseRenewArgs struct {
	RepoArgs
	ID  string `json:"id" jsonschema:"Lease id"`
	TTL string `json:"ttl,omitempty" jsonschema:"new duration from now, such as 30m"`
}

func leaseRenew() *Tool {
	return &Tool{
		Name: "lease_renew", Group: GroupAgents, Title: "Renew a Lease",
		Description: "Extend a Lease you hold to now plus the TTL.",
		RESTOp:      "POST /repos/{owner}/{name}/leases/{id}/renew", Scopes: leaseWriteScopes, Idempotent: true,
		Feature: leasesOn, Args: leaseRenewArgs{}, View: leaseView{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a leaseRenewArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			ttl, err := parseTTL(a.TTL)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, leaseWriteScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			l, err := c.Env.Leases.Renew(ctx, c.P.User, r, a.ID, ttl)
			if err != nil {
				return nil, err
			}
			return toLeaseView(l), nil
		},
	}
}

type leaseReleaseArgs struct {
	RepoArgs
	ID string `json:"id" jsonschema:"Lease id"`
}

func leaseRelease() *Tool {
	return &Tool{
		Name: "lease_release", Group: GroupAgents, Title: "Release a Lease",
		Description: "Give up a Lease you hold.",
		RESTOp:      "DELETE /repos/{owner}/{name}/leases/{id}", Scopes: leaseWriteScopes, Idempotent: true,
		Feature: leasesOn, Args: leaseReleaseArgs{}, View: leaseView{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a leaseReleaseArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, leaseWriteScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			l, err := c.Env.Leases.Release(ctx, c.P.User, r, a.ID)
			if err != nil {
				return nil, err
			}
			return toLeaseView(l), nil
		},
	}
}

type leaseListArgs struct {
	RepoArgs
	All bool `json:"all,omitempty" jsonschema:"include released and expired Leases"`
}

func leaseList() *Tool {
	return &Tool{
		Name: "lease_list", Group: GroupAgents, Title: "List Leases",
		Description: "List the Repository's active Leases with holder and expiry, so you can avoid work someone else holds.",
		RESTOp:      "GET /repos/{owner}/{name}/leases", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Feature: leasesOn, Args: leaseListArgs{}, View: leaseView{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a leaseListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			ls, err := c.Env.Leases.List(ctx, r, a.All)
			if err != nil {
				return nil, err
			}
			out := make([]leaseView, 0, len(ls))
			for _, l := range ls {
				out = append(out, toLeaseView(l))
			}
			return out, nil
		},
	}
}
