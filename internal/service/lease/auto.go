package lease

import (
	"context"
	"encoding/json"

	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Start subscribes to the Event bus and releases Leases automatically (SPEC §14.5): when the Issue closes,
// when the Pull Request linked by `Fixes #N` merges or closes, and when the holder is paused.
func (s *Service) Start(ctx context.Context, b *bus.Bus) {
	if s == nil {
		return
	}
	sub := b.Subscribe()
	go func() {
		defer func() { sub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-sub.C:
				if !ok {
					if sub.Dropped() {
						sub = b.Subscribe()
						continue
					}
					return
				}
				s.OnEvent(ctx, e)
			}
		}
	}()
}

// OnEvent applies the automatic release rules to one Event.
func (s *Service) OnEvent(ctx context.Context, e store.Event) {
	var pl struct {
		Number int    `json:"number"`
		Agent  string `json:"agent"`
	}
	switch e.Type {
	case "issue.closed":
		_ = json.Unmarshal([]byte(e.Payload), &pl)
		if pl.Number > 0 && e.RepoID != "" {
			_ = s.ReleaseOnIssue(ctx, e.RepoID, pl.Number, ReasonIssueClosed)
		}
	case "pull.merged", "pull.closed":
		_ = json.Unmarshal([]byte(e.Payload), &pl)
		if pl.Number < 1 || e.RepoID == "" {
			return
		}
		i, err := s.Store.Q().IssueByNumber(ctx, e.RepoID, pl.Number)
		if err != nil {
			return
		}
		reason := ReasonPRClosed
		if e.Type == "pull.merged" {
			reason = ReasonPRMerged
		}
		for _, n := range issue.ClosingNumbers(i.Title + "\n" + i.Body) {
			_ = s.ReleaseOnIssue(ctx, e.RepoID, n, reason)
		}
	case "agent.paused":
		_ = json.Unmarshal([]byte(e.Payload), &pl)
		if ag, err := s.Store.Q().AgentBySlug(ctx, pl.Agent); err == nil {
			_ = s.ReleaseHolder(ctx, ag.ID, ReasonHolderPause)
		}
	}
}
