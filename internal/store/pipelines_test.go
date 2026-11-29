package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestPipelinesAndStatuses(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		now := time.Now()
		uid := domain.NewID()
		if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
			t.Fatal(err)
		}
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}

		// upsert, list, hide, revive
		row := &PipelineRow{RepoID: r.ID, Path: ".clawhammer/pipeline.yaml", Stem: "pipeline", Name: "ci", Format: "yaml", LastParsedSHA: "a1", Triggers: `["push"]`, JobCount: 3, Errors: "[]", Warnings: "[]", ParsedAt: now}
		if err := q.UpsertPipeline(ctx, row); err != nil {
			t.Fatal(err)
		}
		row2 := *row
		row2.ID, row2.LastParsedSHA, row2.JobCount = "", "a2", 4
		if err := q.UpsertPipeline(ctx, &row2); err != nil {
			t.Fatal(err)
		}
		other := &PipelineRow{RepoID: r.ID, Path: ".clawhammer/pipelines/rel.toml", Stem: "rel", Name: "rel", Format: "toml", Triggers: "[]", Errors: `[{"code":"x"}]`, Warnings: "[]", LastError: "boom", ParsedAt: now}
		if err := q.UpsertPipeline(ctx, other); err != nil {
			t.Fatal(err)
		}
		ps, _ := q.ListPipelines(ctx, r.ID)
		if len(ps) != 2 || ps[0].LastParsedSHA != "a2" || ps[0].JobCount != 4 || ps[1].LastError != "boom" {
			t.Fatalf("%+v", ps)
		}
		if err := q.HidePipelinesExcept(ctx, r.ID, []string{".clawhammer/pipeline.yaml"}, now); err != nil {
			t.Fatal(err)
		}
		if ps, _ = q.ListPipelines(ctx, r.ID); len(ps) != 1 {
			t.Fatal(len(ps))
		}
		if _, err := q.PipelineByStem(ctx, r.ID, "rel"); !isKind(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
		if err := q.UpsertPipeline(ctx, other); err != nil {
			t.Fatal(err)
		}
		if p, err := q.PipelineByStem(ctx, r.ID, "rel"); err != nil || p.DeletedAt != nil {
			t.Fatal("revived", err)
		}
		if err := q.HidePipelinesExcept(ctx, r.ID, nil, now); err != nil {
			t.Fatal(err)
		}
		if ps, _ = q.ListPipelines(ctx, r.ID); len(ps) != 0 {
			t.Fatal("all hidden")
		}

		// index state
		if sha, _ := q.PipelineIndexSHA(ctx, r.ID); sha != "" {
			t.Fatal(sha)
		}
		_ = q.SetPipelineIndex(ctx, r.ID, "s1", now)
		_ = q.SetPipelineIndex(ctx, r.ID, "s2", now)
		if sha, _ := q.PipelineIndexSHA(ctx, r.ID); sha != "s2" {
			t.Fatal(sha)
		}

		// statuses: latest per context wins; rollup
		t0 := now
		ins := func(sha, ctxName, state string, at time.Time) {
			if err := q.InsertCommitStatus(ctx, r.ID, CommitStatus{SHA: sha, Context: ctxName, State: state, Description: "d"}, "", at); err != nil {
				t.Fatal(err)
			}
		}
		ins("c1", "clawhammer/pipelines", StatusFailure, t0)
		ins("c1", "clawhammer/pipelines", StatusSuccess, t0.Add(time.Second))
		ins("c1", "ci/x", StatusPending, t0)
		ins("c2", "clawhammer/pipelines", StatusFailure, t0)
		ls, _ := q.LatestStatuses(ctx, r.ID, "c1")
		if len(ls) != 2 || ls[1].State != StatusSuccess {
			t.Fatalf("%+v", ls)
		}
		roll, err := q.StatusRollups(ctx, r.ID, []string{"c1", "c2", "c3"})
		if err != nil || roll["c1"] != StatusPending || roll["c2"] != StatusFailure || roll["c3"] != "" {
			t.Fatal(roll, err)
		}
		long := make([]rune, 300)
		for i := range long {
			long[i] = 'é'
		}
		if err := q.InsertCommitStatus(ctx, r.ID, CommitStatus{SHA: "c4", Context: "x", State: StatusSuccess, Description: string(long)}, uid, t0); err != nil {
			t.Fatal(err)
		}
		if ls, _ := q.LatestStatuses(ctx, r.ID, "c4"); len([]rune(ls[0].Description)) != 140 {
			t.Fatal("description is cut to 140 characters")
		}

		// backfill listing needs pushed_at
		if rs, _ := q.ReposWithoutPipelineIndex(ctx, 10); len(rs) != 0 {
			t.Fatal("indexed or never pushed repos are not listed")
		}
	})
}

func TestRollup(t *testing.T) {
	for in, want := range map[string]string{"": "", "success": "success", "pending,success": "pending", "success,failure": "failure", "error": "failure"} {
		var s []string
		if in != "" {
			for _, x := range splitComma(in) {
				s = append(s, x)
			}
		}
		if got := Rollup(s); got != want {
			t.Errorf("%q -> %q want %q", in, got, want)
		}
	}
}

func splitComma(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(r)
		}
	}
	return append(out, cur)
}
