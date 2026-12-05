package client

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// AgentCreateOpts are the fields of `agent create`.
type AgentCreateOpts struct {
	Org, Sponsor, Client, Provider, Model, Description string
	Capabilities                                       []string
}

func agentLine(w io.Writer, a domain.Agent) {
	state := "active"
	if a.Paused {
		state = "paused"
	}
	fmt.Fprintf(w, "%s\tsponsor=@%s\tclient=%s\t%s\n", a.Slug, a.Sponsor, a.Client, state)
}

// AgentCreate creates an Agent under an Organization or the signed-in account.
func AgentCreate(ctx context.Context, hostFlag, slug string, o AgentCreateOpts, w io.Writer, opt output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	body := map[string]any{"slug": slug, "sponsor": o.Sponsor}
	for k, v := range map[string]string{"client": o.Client, "provider": o.Provider, "model": o.Model, "description": o.Description} {
		if v != "" {
			body[k] = v
		}
	}
	if len(o.Capabilities) > 0 {
		body["capabilities"] = o.Capabilities
	}
	path := "/user/agents"
	if o.Org != "" {
		path = "/orgs/" + esc(o.Org) + "/agents"
	}
	var out struct {
		Agent domain.Agent `json:"agent"`
	}
	if err := s.Client.Do(ctx, "POST", path, body, &out); err != nil {
		return err
	}
	return output.Print(w, opt, out, func(w io.Writer) {
		fmt.Fprintf(w, "created agent %s, sponsored by @%s\n", out.Agent.Slug, out.Agent.Sponsor)
	})
}

// AgentList lists the Agents of an Organization, or yours and those you sponsor.
func AgentList(ctx context.Context, hostFlag, org string, w io.Writer, opt output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path := "/user/agents"
	if org != "" {
		path = "/orgs/" + esc(org) + "/agents"
	}
	var out struct {
		Agents []domain.Agent `json:"agents"`
	}
	if err := s.Client.Do(ctx, "GET", path, nil, &out); err != nil {
		return err
	}
	return output.Print(w, opt, out, func(w io.Writer) {
		for _, a := range out.Agents {
			agentLine(w, a)
		}
	})
}

// AgentView shows one Agent.
func AgentView(ctx context.Context, hostFlag, slug string, w io.Writer, opt output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Agent domain.Agent `json:"agent"`
	}
	if err := s.Client.Do(ctx, "GET", "/agents/"+esc(slug), nil, &out); err != nil {
		return err
	}
	a := out.Agent
	return output.Print(w, opt, out, func(w io.Writer) {
		fmt.Fprintf(w, "%s (%s)\nsponsor:      @%s\nowner:        %s\nclient:       %s\nmodel:        %s/%s\ncapabilities: %s\nstatus:       %s\n",
			a.Slug, a.DisplayName, a.Sponsor, a.Owner, a.Client, a.Provider, a.Model, strings.Join(a.Capabilities, ", "), map[bool]string{true: "paused", false: "active"}[a.Paused])
	})
}

// AgentSetPaused pauses (with a reason) or resumes an Agent.
func AgentSetPaused(ctx context.Context, hostFlag, slug string, pause bool, reason string, w io.Writer, opt output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	verb, body := "resume", map[string]any{}
	if pause {
		verb, body = "pause", map[string]any{"reason": reason}
	}
	var out struct {
		Agent domain.Agent `json:"agent"`
	}
	if err := s.Client.Do(ctx, "POST", "/agents/"+esc(slug)+"/"+verb, body, &out); err != nil {
		return err
	}
	return output.Print(w, opt, out, func(w io.Writer) { agentLine(w, out.Agent) })
}

// AgentTokenCreate issues an Agent token; the secret is printed once.
func AgentTokenCreate(ctx context.Context, hostFlag, slug, name string, ttl time.Duration, w io.Writer, opt output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	body := map[string]any{"name": name}
	if ttl > 0 {
		body["expires_at"] = time.Now().Add(ttl).UTC().Format(time.RFC3339)
	}
	var out struct {
		Token  domain.Token `json:"token"`
		Secret string       `json:"secret"`
	}
	if err := s.Client.Do(ctx, "POST", "/agents/"+esc(slug)+"/tokens", body, &out); err != nil {
		return err
	}
	return output.Print(w, opt, out, func(w io.Writer) {
		fmt.Fprintf(w, "%s\nThis is the only time the token is shown. Token id: %s\n", out.Secret, out.Token.ID)
	})
}

// AgentTokenRevoke deletes an Agent token.
func AgentTokenRevoke(ctx context.Context, hostFlag, slug, id string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", "/agents/"+esc(slug)+"/tokens/"+esc(id), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "revoked token %s of agent %s\n", id, slug)
	return nil
}
