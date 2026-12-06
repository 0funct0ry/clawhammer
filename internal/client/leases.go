package client

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

func leasesPath(repoSlug string) (string, error) {
	if repoSlug == "" {
		return "", fmt.Errorf("--repo is required")
	}
	o, n, err := splitRepo(repoSlug)
	if err != nil {
		return "", err
	}
	return "/repos/" + esc(o) + "/" + esc(n) + "/leases", nil
}

func leaseLine(w io.Writer, verb string, l *domain.Lease) {
	t := l.Target
	if l.TargetKind == domain.LeaseIssue {
		t = "#" + t
	}
	fmt.Fprintf(w, "%s %s %s (id %s), held by @%s until %s\n", verb, l.TargetKind, t, l.ID, l.Holder, l.ExpiresAt.Local().Format(time.RFC3339))
}

func ttlBody(ttl time.Duration) map[string]any {
	b := map[string]any{}
	if ttl > 0 {
		b["ttl"] = ttl.String()
	}
	return b
}

// LeaseClaim claims a Lease on an Issue, branch or path.
func LeaseClaim(ctx context.Context, hostFlag, repoSlug, kind, target, purpose string, ttl time.Duration, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, err := leasesPath(repoSlug)
	if err != nil {
		return err
	}
	body := ttlBody(ttl)
	body["kind"], body["target"], body["purpose"] = kind, target, purpose
	var l domain.Lease
	if err := s.Client.Do(ctx, "POST", p, body, &l); err != nil {
		return err
	}
	return output.Print(w, o, l, func(w io.Writer) { leaseLine(w, "claimed", &l) })
}

// LeaseRenew extends a Lease from now.
func LeaseRenew(ctx context.Context, hostFlag, repoSlug, id string, ttl time.Duration, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, err := leasesPath(repoSlug)
	if err != nil {
		return err
	}
	var l domain.Lease
	if err := s.Client.Do(ctx, "POST", p+"/"+esc(id)+"/renew", ttlBody(ttl), &l); err != nil {
		return err
	}
	return output.Print(w, o, l, func(w io.Writer) { leaseLine(w, "renewed", &l) })
}

// LeaseRelease gives a Lease up (or, with breakIt, breaks someone else's as an admin or Sponsor).
func LeaseRelease(ctx context.Context, hostFlag, repoSlug, id string, breakIt bool, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, err := leasesPath(repoSlug)
	if err != nil {
		return err
	}
	var l domain.Lease
	if breakIt {
		err = s.Client.Do(ctx, "POST", p+"/"+esc(id)+"/break", map[string]any{}, &l)
	} else {
		err = s.Client.Do(ctx, "DELETE", p+"/"+esc(id), nil, &l)
	}
	if err != nil {
		return err
	}
	verb := "released"
	if breakIt {
		verb = "broke"
	}
	return output.Print(w, o, l, func(w io.Writer) { leaseLine(w, verb, &l) })
}

// LeaseList lists the Repository's active Leases (all = also released and expired ones).
func LeaseList(ctx context.Context, hostFlag, repoSlug string, all bool, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, err := leasesPath(repoSlug)
	if err != nil {
		return err
	}
	if all {
		p += "?all=true"
	}
	var ls []domain.Lease
	if err := s.Client.Do(ctx, "GET", p, nil, &ls); err != nil {
		return err
	}
	return output.Print(w, o, ls, func(w io.Writer) {
		if len(ls) == 0 {
			fmt.Fprintln(w, "no active Leases")
			return
		}
		rows := make([][]string, 0, len(ls))
		for _, l := range ls {
			state := time.Until(l.ExpiresAt).Round(time.Second).String()
			if l.ReleasedAt != nil {
				state = "released (" + l.ReleasedReason + ")"
			}
			rows = append(rows, []string{l.ID, l.TargetKind, l.Target, "@" + l.Holder, state, l.Purpose})
		}
		output.Table(w, []string{"ID", "KIND", "TARGET", "HOLDER", "LEFT", "PURPOSE"}, rows)
	})
}
