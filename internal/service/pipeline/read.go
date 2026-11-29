package pipeline

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ErrDisabled is returned (as a 404 by the HTTP layer) when the Pipelines feature is off.
func errDisabled() error {
	return domain.Err(domain.ErrNotFound, "feature.disabled", "Pipelines are switched off for this Repository")
}

// Summary is one entry of the Pipelines list.
type Summary struct {
	Stem      string       `json:"stem"`
	Name      string       `json:"name"`
	Path      string       `json:"path"`
	Format    string       `json:"format"`
	SHA       string       `json:"sha"`
	Triggers  []string     `json:"triggers"`
	JobCount  int          `json:"job_count"`
	Valid     bool         `json:"valid"`
	LastError string       `json:"last_error,omitempty"`
	Errors    []parse.Diag `json:"errors"`
	Warnings  []parse.Diag `json:"warnings"`
}

func summaryOf(res *validate.Result, sha string) Summary {
	name := res.Stem
	if res.Pipeline != nil && res.Pipeline.Name != "" {
		name = string(res.Pipeline.Name)
	}
	s := Summary{Stem: res.Stem, Name: name, Path: res.Path, Format: res.Format, SHA: sha, Triggers: TriggerKinds(res),
		JobCount: JobCount(res), Valid: res.OK, Errors: res.Errors, Warnings: res.Warnings}
	if len(res.Errors) > 0 {
		e := res.Errors[0]
		s.LastError = e.Code + ": " + e.Message
	}
	return s
}

// resolve turns a branch, tag or sha into a commit sha ("" ref means the default branch).
func (s *Service) resolve(r *domain.Repo, ref string) (string, error) {
	if ref == "" {
		ref = r.DefaultBranch
	}
	sha, _, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev(ref)
	if err != nil || sha == "" {
		return "", domain.Err(domain.ErrNotFound, "repo.ref_not_found", "that ref does not exist")
	}
	return sha, nil
}

// Evaluate validates the Pipeline files of a ref on the fly.
func (s *Service) Evaluate(ctx context.Context, r *domain.Repo, ref string) ([]*validate.Result, string, error) {
	if !s.enabled(ctx, r) {
		return nil, "", errDisabled()
	}
	sha, err := s.resolve(r, ref)
	if err != nil {
		return nil, "", err
	}
	files, _, err := s.discover(r, sha)
	if err != nil {
		return nil, "", err
	}
	s.parsed.Add(1)
	return validate.Files(files), sha, nil
}

// List returns the Pipelines of a ref. The default branch is served from the
// index (rebuilt lazily when stale); other refs are validated on the fly.
func (s *Service) List(ctx context.Context, r *domain.Repo, ref string) ([]Summary, error) {
	if !s.enabled(ctx, r) {
		return nil, errDisabled()
	}
	if ref == "" || ref == r.DefaultBranch {
		tip, err := s.resolve(r, "")
		if err != nil {
			return []Summary{}, nil // empty repository
		}
		if idx, _ := s.Store.Q().PipelineIndexSHA(ctx, r.ID); idx != tip {
			if err := s.IndexDefault(ctx, r); err != nil {
				return nil, err
			}
		}
		rows, err := s.Store.Q().ListPipelines(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		out := make([]Summary, 0, len(rows))
		for _, p := range rows {
			out = append(out, summaryOfRow(p))
		}
		return out, nil
	}
	rs, sha, err := s.Evaluate(ctx, r, ref)
	if err != nil {
		return nil, err
	}
	out := make([]Summary, 0, len(rs))
	for _, res := range rs {
		out = append(out, summaryOf(res, sha))
	}
	return out, nil
}

func summaryOfRow(p *store.PipelineRow) Summary {
	s := Summary{Stem: p.Stem, Name: p.Name, Path: p.Path, Format: p.Format, SHA: p.LastParsedSHA, JobCount: p.JobCount, LastError: p.LastError,
		Triggers: []string{}, Errors: []parse.Diag{}, Warnings: []parse.Diag{}}
	_ = json.Unmarshal([]byte(p.Triggers), &s.Triggers)
	_ = json.Unmarshal([]byte(p.Errors), &s.Errors)
	_ = json.Unmarshal([]byte(p.Warnings), &s.Warnings)
	s.Valid = len(s.Errors) == 0
	return s
}

// GraphNode and GraphEdge describe the Job DAG for the UI.
type GraphNode struct {
	Key        string   `json:"key"`
	Name       string   `json:"name"`
	Image      string   `json:"image,omitempty"`
	Needs      []string `json:"needs"`
	When       string   `json:"when,omitempty"`
	MatrixSize int      `json:"matrix_size"`
	Steps      int      `json:"steps"`
	Services   []string `json:"services,omitempty"`
	EnvKeys    []string `json:"env_keys,omitempty"`
	Depth      int      `json:"depth"`
}

// GraphEdge is a `needs` edge.
type GraphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Graph is the Job DAG: columns are the longest `needs` depth.
type Graph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

func graphOf(p *model.Pipeline) *Graph {
	g := &Graph{Nodes: []GraphNode{}, Edges: []GraphEdge{}}
	depth := map[string]int{}
	needs := map[string][]string{}
	for _, j := range p.Jobs {
		needs[j.Key] = j.Value.Needs
	}
	var d func(k string, seen int) int
	d = func(k string, seen int) int {
		if v, ok := depth[k]; ok {
			return v
		}
		if seen > len(needs) {
			return 0
		}
		m := 0
		for _, n := range needs[k] {
			if _, ok := needs[n]; ok {
				if x := d(n, seen+1) + 1; x > m {
					m = x
				}
			}
		}
		depth[k] = m
		return m
	}
	for _, e := range p.Jobs {
		j := e.Value
		img := string(j.Image)
		if img == "" && p.Defaults != nil {
			img = string(p.Defaults.Image)
		}
		size := 1
		if ex, err := plan.Expand(j.Matrix); err == nil {
			size = len(ex.Combos)
		}
		name := string(j.Name)
		if name == "" {
			name = e.Key
		}
		var env []string
		for _, ev := range j.Env {
			env = append(env, ev.Key)
		}
		var sv []string
		for _, x := range j.Services {
			sv = append(sv, x.Key)
		}
		n := GraphNode{Key: e.Key, Name: name, Image: img, Needs: append([]string{}, j.Needs...), When: string(j.When),
			MatrixSize: size, Steps: len(j.Steps), Services: sv, EnvKeys: env, Depth: d(e.Key, 0)}
		g.Nodes = append(g.Nodes, n)
		for _, nd := range j.Needs {
			g.Edges = append(g.Edges, GraphEdge{From: nd, To: e.Key})
		}
	}
	return g
}

// Detail is the full definition of one Pipeline at a ref.
type Detail struct {
	Summary
	BlobSHA string          `json:"blob_sha"`
	Source  string          `json:"source"`
	Model   *model.Pipeline `json:"model,omitempty"`
	Graph   *Graph          `json:"graph,omitempty"`
}

// Get returns one Pipeline at a ref, validated on the fly (source, model, graph, diagnostics).
func (s *Service) Get(ctx context.Context, r *domain.Repo, ref, stem string) (*Detail, *validate.Result, error) {
	rs, sha, err := s.Evaluate(ctx, r, ref)
	if err != nil {
		return nil, nil, err
	}
	for _, res := range rs {
		if res.Stem != stem {
			continue
		}
		files, blobs, err := s.discover(r, sha)
		if err != nil {
			return nil, nil, err
		}
		d := &Detail{Summary: summaryOf(res, sha), BlobSHA: blobs[res.Path]}
		for _, f := range files {
			if f.Path == res.Path {
				d.Source = f.Content
			}
		}
		if res.OK && res.Pipeline != nil {
			d.Model = res.Pipeline
			d.Graph = graphOf(res.Pipeline)
		}
		return d, res, nil
	}
	return nil, nil, domain.Err(domain.ErrNotFound, "pipeline.not_found", "pipeline not found")
}

// PlanRequest is the event simulation input.
type PlanRequest struct {
	Event        string            `json:"event"`
	Ref          string            `json:"ref"`
	Inputs       map[string]string `json:"inputs"`
	ChangedPaths []string          `json:"changed_paths"`
	PR           *struct {
		Number int      `json:"number"`
		Base   string   `json:"base"`
		Head   string   `json:"head"`
		Draft  bool     `json:"draft"`
		Labels []string `json:"labels"`
		Action string   `json:"action"`
	} `json:"pr"`
}

// Plan simulates an event against the Pipeline definition at defRef (default branch when empty).
func (s *Service) Plan(ctx context.Context, r *domain.Repo, defRef, stem string, req PlanRequest, baseURL string) (*plan.Plan, []plan.InputError, error) {
	_, res, err := s.Get(ctx, r, defRef, stem)
	if err != nil {
		return nil, nil, err
	}
	if !res.OK {
		return nil, nil, domain.Err(domain.ErrInvalid, "pipeline.invalid", "the Pipeline has validation errors; fix them first")
	}
	if req.Event == "" {
		req.Event = plan.KindPush
	}
	ev := plan.Event{Kind: req.Event, Ref: req.Ref, Inputs: req.Inputs, ChangedPaths: req.ChangedPaths, PathsKnown: len(req.ChangedPaths) > 0,
		DefaultBranch: r.DefaultBranch, Actor: "simulator"}
	if ev.Ref == "" {
		ev.Ref = r.DefaultBranch
	}
	if req.PR != nil {
		ev.PR = &plan.PREvent{Number: req.PR.Number, Base: req.PR.Base, Head: req.PR.Head, Draft: req.PR.Draft, Labels: req.PR.Labels, Action: req.PR.Action}
	} else if req.Event == plan.KindPullRequest {
		ev.PR = &plan.PREvent{Base: plan.BranchName(ev.Ref), Action: "opened"}
	}
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = r.Owner, r.Name
	cfg.RepoURL = strings.TrimRight(baseURL, "/") + "/" + r.Owner + "/" + r.Name
	return plan.Build(res.Pipeline, stem, ev, cfg, nil)
}

// Found is one Pipeline file discovered at a commit, validated, with its blob sha.
type Found struct {
	*validate.Result
	BlobSHA string
	// Source is the file text at the commit.
	Source string
}

// EvaluateSHA discovers and validates the Pipelines of one commit (used to create Runs for a push or Pull Request).
func (s *Service) EvaluateSHA(ctx context.Context, r *domain.Repo, sha string) ([]Found, error) {
	if !s.enabled(ctx, r) {
		return nil, errDisabled()
	}
	files, blobs, err := s.discover(r, sha)
	if err != nil {
		return nil, err
	}
	rs := validate.Files(files)
	out := make([]Found, len(rs))
	src := map[string]string{}
	for _, f := range files {
		src[f.Path] = f.Content
	}
	for i, res := range rs {
		out[i] = Found{Result: res, BlobSHA: blobs[res.Path], Source: src[res.Path]}
	}
	return out, nil
}
