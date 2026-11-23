// Package activity computes the Repository Pulse, Contributors and Code frequency (M10.4).
package activity

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Periods maps the period query value to its length.
var Periods = map[string]time.Duration{
	"day":   24 * time.Hour,
	"week":  7 * 24 * time.Hour,
	"month": 30 * 24 * time.Hour,
	"year":  365 * 24 * time.Hour,
}

// maxCommits bounds the history walked for one report.
const maxCommits = 5000

// Service computes activity reports.
type Service struct {
	Store  *store.Store
	Engine *gitengine.Engine
	Now    func() time.Time
}

// New returns an activity service.
func New(st *store.Store, e *gitengine.Engine) *Service {
	return &Service{Store: st, Engine: e, Now: time.Now}
}

// Day is the commit count of one UTC day.
type Day struct {
	Date    string `json:"date"`
	Commits int    `json:"commits"`
}

// Contributor is one author's commits in the period.
type Contributor struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Commits int    `json:"commits"`
}

// Week is the commit count of one ISO-week starting Monday.
type Week struct {
	Week    string `json:"week"`
	Commits int    `json:"commits"`
}

// Report is the GET .../activity document.
type Report struct {
	Period       string        `json:"period"`
	Since        time.Time     `json:"since"`
	Branch       string        `json:"branch"`
	Commits      int           `json:"commits"`
	Authors      int           `json:"authors"`
	Daily        []Day         `json:"daily"`
	Contributors []Contributor `json:"contributors"`
	Frequency    []Week        `json:"frequency"`
	store.PulseCounts
	Summary string `json:"summary"`
}

// Get builds the report for the Repository's default branch over the period (day|week|month|year).
func (s *Service) Get(ctx context.Context, r *domain.Repo, period string) (*Report, error) {
	dur, ok := Periods[period]
	if !ok {
		return nil, domain.Err(domain.ErrInvalid, "activity.period", "period must be day, week, month or year")
	}
	now := s.Now().UTC()
	since := now.Add(-dur)
	rep := &Report{Period: period, Since: since, Branch: r.DefaultBranch, Daily: []Day{}, Contributors: []Contributor{}, Frequency: []Week{}}

	days := map[string]int{}
	weeks := map[string]int{}
	authors := map[string]*Contributor{}
	if !r.Empty {
		rd := s.Engine.Reader(r.OwnerID, r.ID)
		if sha, _, err := rd.ResolveRev(r.DefaultBranch); err == nil && sha != "" {
			cs, _, err := rd.LogFiltered(sha, "", gitengine.LogFilter{Since: since}, 0, maxCommits)
			if err != nil {
				return nil, err
			}
			for _, c := range cs {
				w := c.Author.When.UTC()
				days[w.Format("2006-01-02")]++
				wk := w.AddDate(0, 0, -((int(w.Weekday()) + 6) % 7))
				weeks[wk.Format("2006-01-02")]++
				key := strings.ToLower(c.Author.Email)
				a := authors[key]
				if a == nil {
					a = &Contributor{Name: c.Author.Name, Email: c.Author.Email}
					authors[key] = a
				}
				a.Commits++
				rep.Commits++
			}
		}
	}
	// Dense daily series so charts have no gaps (capped at 90 bars; longer periods bucket by week).
	if period == "year" {
		for k, v := range weeks {
			rep.Daily = append(rep.Daily, Day{k, v})
		}
	} else {
		n := int(dur / (24 * time.Hour))
		for i := n - 1; i >= 0; i-- {
			d := now.AddDate(0, 0, -i).Format("2006-01-02")
			rep.Daily = append(rep.Daily, Day{d, days[d]})
		}
	}
	sort.Slice(rep.Daily, func(i, j int) bool { return rep.Daily[i].Date < rep.Daily[j].Date })
	for k, v := range weeks {
		rep.Frequency = append(rep.Frequency, Week{k, v})
	}
	sort.Slice(rep.Frequency, func(i, j int) bool { return rep.Frequency[i].Week < rep.Frequency[j].Week })
	for _, a := range authors {
		rep.Contributors = append(rep.Contributors, *a)
	}
	sort.Slice(rep.Contributors, func(i, j int) bool {
		if rep.Contributors[i].Commits != rep.Contributors[j].Commits {
			return rep.Contributors[i].Commits > rep.Contributors[j].Commits
		}
		return rep.Contributors[i].Name < rep.Contributors[j].Name
	})
	rep.Authors = len(rep.Contributors)

	pc, err := s.Store.Q().PulseCounts(ctx, r.ID, since)
	if err != nil {
		return nil, err
	}
	rep.PulseCounts = pc
	rep.Summary = fmt.Sprintf("In the past %s, %d %s merged and %d opened; %d %s closed and %d opened; %d %s pushed %d %s to %s.",
		period, pc.PullsMerged, plural(pc.PullsMerged, "pull request was", "pull requests were"), pc.PullsOpened,
		pc.IssuesClosed, plural(pc.IssuesClosed, "issue was", "issues were"), pc.IssuesOpened,
		rep.Authors, plural(rep.Authors, "author", "authors"), rep.Commits, plural(rep.Commits, "commit", "commits"), r.DefaultBranch)
	return rep, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
