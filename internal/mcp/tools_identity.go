package mcp

import (
	"context"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

type whoamiArgs struct{}

type whoamiView struct {
	Principal string `json:"principal"`
	Kind      string `json:"kind"`
	Sponsor   string `json:"sponsor,omitempty"`
	// Capabilities lists an Agent's declared capabilities (§14.2); absent for Users.
	Capabilities []string   `json:"capabilities,omitempty"`
	Token        string     `json:"token"`
	Scopes       []string   `json:"scopes"`
	Repos        []string   `json:"repos,omitempty"`
	Expires      *time.Time `json:"expires,omitempty"`
	Server       string     `json:"server_version"`
	Features     []string   `json:"features"`
	Tools        []string   `json:"tools"`
	RateLimit    rateView   `json:"rate_limit"`
}

type rateView struct {
	PerMinute int `json:"per_minute"`
}

func whoami() *Tool {
	return &Tool{
		Name: "whoami", Group: GroupIdentity, Title: "Who am I",
		Description: "Return the calling principal, token scopes, repository allow-list (null = all), expiry, enabled features and the tools visible to this session.",
		ReadOnly:    true, Idempotent: true, Args: whoamiArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			v := whoamiView{
				Principal: c.P.User.Username, Kind: kindOf(c.P.User.Kind), Token: c.P.Token.Name,
				Scopes: c.P.Token.Scopes, Expires: c.P.Token.ExpiresAt, Server: c.Env.Version,
				Features: []string{"mcp"}, RateLimit: rateView{PerMinute: c.Env.Cfg.RateLimitPerMinute},
			}
			if len(c.P.Token.RepoIDs) > 0 {
				v.Repos = c.P.Token.RepoIDs
			}
			if c.Env.Agents {
				v.Features = append(v.Features, "agents")
				if c.P.User.IsAgent() {
					if a, err := c.Env.Store.Q().AgentByID(ctx, c.P.User.ID); err == nil {
						v.Sponsor, v.Capabilities = a.Sponsor, a.Capabilities
					}
				}
			}
			for _, t := range c.Env.Registry.All() {
				if c.Env.Visible(t, c.P, c.N) {
					v.Tools = append(v.Tools, t.Name)
				}
			}
			return v, nil
		},
	}
}

func kindOf(k string) string {
	if k == "" {
		return domain.KindUser
	}
	return k
}

// DefaultRegistry returns the registry of all built-in tools; groups plug in
// here as they are added.
func DefaultRegistry() *Registry {
	r := &Registry{}
	r.Add(whoami())
	r.Add(policyExplain())
	for _, t := range []*Tool{leaseClaim(), leaseRenew(), leaseRelease(), leaseList(), planSubmit(), planGet(), trajectoryUpload()} {
		r.Add(t)
	}
	r.Add(repoList())
	r.Add(repoGet())
	r.Add(treeList())
	r.Add(fileRead())
	r.Add(commitLog())
	r.Add(commitGet())
	r.Add(compare())
	r.Add(codeGrep())
	r.Add(issueList())
	r.Add(issueGet())
	r.Add(issueCreate())
	r.Add(issueUpdate())
	r.Add(issueComment())
	for _, t := range []*Tool{pipelineList(), pipelineValidate(), runList(), runGet(), runTrigger(), runCancel(), runFailures(), jobLog(), releaseList(), releaseGet()} {
		r.Add(t)
	}
	for _, t := range []*Tool{prList(), prGet(), prFiles(), prDiff(), prCreate(), prUpdate(), prComment(), prReview(), prMerge()} {
		r.Add(t)
	}
	return r
}
