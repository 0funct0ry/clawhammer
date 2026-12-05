package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type pipelineItem struct {
	Stem     string   `json:"stem"`
	Name     string   `json:"name,omitempty"`
	Path     string   `json:"path"`
	Format   string   `json:"format"`
	Valid    bool     `json:"valid"`
	Triggers []string `json:"triggers,omitempty"`
	Jobs     int      `json:"jobs"`
	Error    string   `json:"error,omitempty"`
}

type pipelineListArgs struct {
	RepoArgs
	Ref    string   `json:"ref,omitempty" jsonschema:"branch, tag or commit; default the default branch"`
	Fields []string `json:"fields,omitempty"`
}

func pipelineList() *Tool {
	return &Tool{
		Name: "pipeline_list", Group: GroupCICD, Title: "List Pipelines",
		Description: "Pipelines defined in a Repository at a ref: stem, format (yaml/toml), validity and a trigger summary.",
		RESTOp:      "GET /repos/{owner}/{name}/pipelines", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: pipelineListArgs{}, View: pipelineItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a pipelineListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			list, err := c.Env.Pipelines.List(ctx, r, a.Ref)
			if err != nil {
				return nil, err
			}
			l := &List{Items: make([]any, 0, len(list))}
			for _, s := range list {
				l.Items = append(l.Items, pipelineItem{Stem: s.Stem, Name: s.Name, Path: s.Path, Format: s.Format, Valid: s.Valid, Triggers: s.Triggers, Jobs: s.JobCount, Error: s.LastError})
			}
			return l, nil
		},
	}
}

type diagView struct {
	At      string `json:"at"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

type validateArgs struct {
	Content string `json:"content" jsonschema:"the Pipeline file text (max 256 KiB)"`
	Format  string `json:"format" jsonschema:"yaml or toml"`
	Path    string `json:"path,omitempty" jsonschema:"file name used in messages"`
}

type validateView struct {
	Valid    bool       `json:"valid"`
	Errors   []diagView `json:"errors"`
	Warnings []diagView `json:"warnings"`
}

const maxValidateBytes = 256 << 10

func pipelineValidate() *Tool {
	return &Tool{
		Name: "pipeline_validate", Group: GroupCICD, Title: "Validate a Pipeline file",
		Description: "Validate Pipeline text (yaml or toml) without a Repository or saving anything. Returns valid, errors and warnings as file:line:col with a code and message.",
		RESTOp:      "POST /pipelines/validate", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: validateArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a validateArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if err := c.P.checkScope(domain.ScopeRepoRead, ""); err != nil {
				return nil, err
			}
			ext := map[string]string{"yaml": ".yml", "toml": ".toml"}[a.Format]
			if ext == "" {
				return nil, invalidArg("format must be one of: yaml, toml")
			}
			if len(a.Content) > maxValidateBytes {
				return nil, domain.Err(domain.ErrTooLarge, "pipeline.validate.too_large", "content is larger than 256 KiB")
			}
			shown := a.Path
			if shown == "" {
				shown = "pipeline" + ext
			}
			res := validate.Files([]validate.File{{Path: ".clawhammer/pipelines/pipeline" + ext, Content: a.Content}})[0]
			conv := func(ds []parse.Diag) []diagView {
				out := make([]diagView, 0, len(ds))
				for _, d := range ds {
					out = append(out, diagView{At: fmt.Sprintf("%s:%d:%d", shown, d.Line, d.Col), Code: d.Code, Message: d.Message, Hint: d.Hint})
				}
				return out
			}
			return validateView{Valid: res.OK, Errors: conv(res.Errors), Warnings: conv(res.Warnings)}, nil
		},
	}
}

type runItem struct {
	Number     int        `json:"number"`
	Pipeline   string     `json:"pipeline"`
	Title      string     `json:"title,omitempty"`
	Status     string     `json:"status"`
	Conclusion string     `json:"conclusion,omitempty"`
	Trigger    string     `json:"trigger"`
	Ref        string     `json:"ref"`
	SHA        string     `json:"sha"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

func toRunItem(r *store.Run) runItem {
	return runItem{Number: r.Number, Pipeline: r.PipelineStem, Title: r.Title, Status: r.Status, Conclusion: r.Conclusion, Trigger: r.Trigger,
		Ref: strings.TrimPrefix(strings.TrimPrefix(r.Ref, "refs/heads/"), "refs/tags/"), SHA: shortSHA(r.SHA), CreatedAt: r.CreatedAt, StartedAt: r.StartedAt, FinishedAt: r.CompletedAt}
}

type runListArgs struct {
	RepoArgs
	Pipeline   string   `json:"pipeline,omitempty" jsonschema:"Pipeline stem"`
	Branch     string   `json:"branch,omitempty"`
	Status     string   `json:"status,omitempty" jsonschema:"queued, running or completed"`
	Conclusion string   `json:"conclusion,omitempty" jsonschema:"success, failure, cancelled, ..."`
	Trigger    string   `json:"trigger,omitempty"`
	Actor      string   `json:"actor,omitempty"`
	PR         int      `json:"pr,omitempty" jsonschema:"Pull Request number"`
	Limit      int      `json:"limit,omitempty"`
	Cursor     string   `json:"cursor,omitempty"`
	Fields     []string `json:"fields,omitempty"`
}

func runList() *Tool {
	return &Tool{
		Name: "run_list", Group: GroupCICD, Title: "List Runs",
		Description: "Runs of a Repository, newest first, with filters. Paged (default 20). Use run_get for Jobs and run_failures for what failed.",
		RESTOp:      "GET /repos/{owner}/{name}/runs", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: runListArgs{}, View: runItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a runListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			before, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.runsRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			q := c.Env.Store.Q()
			f := store.RunFilter{RepoID: r.ID, Pipeline: a.Pipeline, Status: a.Status, Conclusion: a.Conclusion, Trigger: a.Trigger, Actor: a.Actor}
			if a.Branch != "" {
				f.Ref = "refs/heads/" + strings.TrimPrefix(a.Branch, "refs/heads/")
			}
			if a.PR > 0 {
				pr, err := q.IssueByNumber(ctx, r.ID, a.PR)
				if err != nil {
					return nil, domain.Err(domain.ErrNotFound, "pull.not_found", "pull request not found")
				}
				f.PRID = pr.ID
			}
			limit := ClampLimit(a.Limit)
			f.BeforeNumber, f.Limit = before, limit+1
			rows, err := q.ListRuns(ctx, f)
			if err != nil {
				return nil, err
			}
			l := &List{Items: []any{}}
			l.CursorFn = func(kept int) string { return EncodeCursor(rows[kept-1].Number) }
			for i, x := range rows {
				if i == limit {
					l.NextCursor = EncodeCursor(rows[limit-1].Number)
					break
				}
				l.Items = append(l.Items, toRunItem(x))
			}
			return l, nil
		},
	}
}

type runRefArgs struct {
	RepoArgs
	Number int `json:"number" jsonschema:"Run number"`
}

type jobItem struct {
	ID         string `json:"id"`
	Key        string `json:"key"`
	Name       string `json:"name,omitempty"`
	Check      string `json:"check,omitempty"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion,omitempty"`
	Attempt    int    `json:"attempt"`
	DurationS  int    `json:"duration_s,omitempty"`
	LogLines   int64  `json:"log_lines,omitempty"`
}

type runGetView struct {
	runItem
	ActorID string    `json:"actor_id,omitempty"`
	Reason  string    `json:"reason,omitempty"`
	Jobs    []jobItem `json:"jobs"`
}

func runGet() *Tool {
	return &Tool{
		Name: "run_get", Group: GroupCICD, Title: "Get a Run",
		Description: "Run header, trigger and conclusion, and its Jobs with status, conclusion, duration and attempt. Never includes logs: use run_failures or job_log.",
		RESTOp:      "GET /repos/{owner}/{name}/runs/{n}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: runRefArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a runRefArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.runsRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			q := c.Env.Store.Q()
			run, err := q.RunByNumber(ctx, r.ID, a.Number)
			if err != nil {
				return nil, err
			}
			jobs, err := q.JobsOfRun(ctx, run.ID)
			if err != nil {
				return nil, err
			}
			out := runGetView{runItem: toRunItem(run), ActorID: run.TriggerActorID, Reason: run.Reason, Jobs: []jobItem{}}
			for _, j := range jobs {
				ji := jobItem{ID: j.ID, Key: j.Key, Name: j.Name, Check: j.CheckName, Status: j.Status, Conclusion: j.Conclusion, Attempt: j.Attempt, LogLines: j.LogLines}
				if j.StartedAt != nil && j.CompletedAt != nil {
					ji.DurationS = int(j.CompletedAt.Sub(*j.StartedAt).Seconds())
				}
				out.Jobs = append(out.Jobs, ji)
			}
			return out, nil
		},
	}
}

type triggerArgs struct {
	RepoArgs
	Pipeline       string            `json:"pipeline" jsonschema:"Pipeline stem (see pipeline_list)"`
	Ref            string            `json:"ref,omitempty" jsonschema:"branch or tag; default the default branch"`
	Inputs         map[string]string `json:"inputs,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
}

func runTrigger() *Tool {
	return &Tool{
		Name: "run_trigger", Group: GroupCICD, Title: "Start a Run",
		Description: "Start a Pipeline manually at a ref with inputs. Same validation and refusals as the REST dispatch; recorded as started by the token's User.",
		RESTOp:      "POST /repos/{owner}/{name}/pipelines/{stem}/runs", Scopes: pipelineWrite,
		Args: triggerArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a triggerArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Pipeline == "" {
				return nil, invalidArg("pipeline is required")
			}
			r, err := c.Env.runsWriteRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			run, err := c.Env.Starter.Dispatch(ctx, runsvc.DispatchRequest{Repo: r, Stem: a.Pipeline, Ref: a.Ref, Inputs: a.Inputs, ActorID: c.P.User.ID, Actor: c.P.User.Username})
			if err != nil {
				return nil, err
			}
			return toRunItem(run), nil
		},
	}
}

func runCancel() *Tool {
	return &Tool{
		Name: "run_cancel", Group: GroupCICD, Title: "Cancel a Run",
		Description: "Cancel a queued or running Run. Running Jobs are stopped; this cannot be undone.",
		RESTOp:      "POST /repos/{owner}/{name}/runs/{n}/cancel", Scopes: pipelineWrite, Destructive: true, Idempotent: true,
		Args: runRefArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a runRefArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.runsWriteRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			run, err := c.Env.Store.Q().RunByNumber(ctx, r.ID, a.Number)
			if err != nil {
				return nil, err
			}
			out, err := c.Env.Runs.Cancel(ctx, run.ID, "cancelled by "+c.P.User.Username)
			if err != nil {
				return nil, err
			}
			return toRunItem(out), nil
		},
	}
}

// canReadRepo is the read-access predicate JobTarget needs.
func (e *Env) canReadRepo(ctx context.Context, p Principal) func(*domain.Repo) bool {
	return func(r *domain.Repo) bool { return e.Repos.Access.Can(ctx, p.User, r, access.Read) }
}
