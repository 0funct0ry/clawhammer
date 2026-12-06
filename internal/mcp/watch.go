package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// subscribe records a session's subscription after checking the URI and access (D10).
func (e *Env) subscribe(ctx context.Context, ls *liveServer, uri string) error {
	r, ok := parseResURI(uri)
	if !ok || (r.Kind != "failures" && r.Kind != "run" && r.Kind != "plan") {
		return rpcErr(&protoError{"only run, run failures and plan resources can be subscribed to"})
	}
	check := e.runsRepo
	if r.Kind == "plan" {
		check = func(ctx context.Context, p Principal, owner, name string) (*domain.Repo, error) {
			return e.repoFor(ctx, p, owner, name, domain.ScopeRepoRead)
		}
	}
	if _, err := check(ctx, ls.P, r.Owner, r.Repo); err != nil {
		return resourceErr(uri, mapError(err, ""))
	}
	ls.mu.Lock()
	defer ls.mu.Unlock()
	if !ls.subs[uri] && len(ls.subs) >= MaxSubscriptions {
		return rpcErr(&protoError{"too many subscriptions in this session"})
	}
	ls.subs[uri] = true
	return nil
}

func (ls *liveServer) unsubscribe(uri string) {
	ls.mu.Lock()
	delete(ls.subs, uri)
	ls.mu.Unlock()
}

func (ls *liveServer) subscribed(uri string) bool {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	return ls.subs[uri]
}

// Watch turns run.completed events from the bus into resources/updated
// notifications. Access is re-checked per event and per subscriber, so a
// reader whose access was revoked stops receiving them. Run it in a goroutine.
func (h *Handler) Watch(ctx context.Context) {
	if h.Env.Bus == nil {
		return
	}
	sub := h.Env.Bus.Subscribe()
	defer sub.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-sub.C:
			if !ok {
				return
			}
			if ev.RepoID == "" {
				continue
			}
			if strings.HasPrefix(ev.Type, "plan.") {
				h.planUpdated(ctx, ev)
				continue
			}
			if ev.Type != "run.completed" {
				continue
			}
			var d struct {
				Number int `json:"number"`
			}
			if json.Unmarshal([]byte(ev.Payload), &d) != nil || d.Number == 0 {
				continue
			}
			repo, err := h.Env.Store.Q().RepoByID(ctx, ev.RepoID)
			if err != nil {
				continue
			}
			h.mu.Lock()
			live := append([]*liveServer(nil), h.live...)
			h.mu.Unlock()
			for _, ls := range live {
				for _, uri := range []string{runURI(repo.Owner, repo.Name, d.Number, false), runURI(repo.Owner, repo.Name, d.Number, true)} {
					if !ls.subscribed(uri) {
						continue
					}
					if _, err := h.Env.runsRepo(ctx, ls.P, repo.Owner, repo.Name); err != nil {
						continue
					}
					_ = ls.srv.ResourceUpdated(ctx, &sdk.ResourceUpdatedNotificationParams{URI: uri})
				}
			}
		}
	}
}

// planUpdated tells sessions subscribed to an Issue's plan resource that a Plan was proposed or decided.
// Access is re-checked per subscriber, as for Runs.
func (h *Handler) planUpdated(ctx context.Context, ev store.Event) {
	var d struct {
		Number int `json:"number"`
	}
	if json.Unmarshal([]byte(ev.Payload), &d) != nil || d.Number == 0 {
		return
	}
	repo, err := h.Env.Store.Q().RepoByID(ctx, ev.RepoID)
	if err != nil {
		return
	}
	uri := "clawhammer://" + repo.Owner + "/" + repo.Name + "/issues/" + strconv.Itoa(d.Number) + "/plan"
	h.mu.Lock()
	live := append([]*liveServer(nil), h.live...)
	h.mu.Unlock()
	for _, ls := range live {
		if !ls.subscribed(uri) {
			continue
		}
		if _, err := h.Env.repoFor(ctx, ls.P, repo.Owner, repo.Name, domain.ScopeRepoRead); err != nil {
			continue
		}
		_ = ls.srv.ResourceUpdated(ctx, &sdk.ResourceUpdatedNotificationParams{URI: uri})
	}
}
