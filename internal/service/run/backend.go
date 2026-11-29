package run

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Backend adapts the Service to the Runner protocol (proto.Server). Heartbeat, AppendLogs,
// StepUpdate and Complete come from the embedded Service.
type Backend struct {
	*Service
	// CloneBase is the base URL Runners clone from (the loopback listen address for the embedded Runner).
	CloneBase string
	// ServerURL is the public URL, exposed to Jobs as CLAWHAMMER_SERVER_URL and in plan.repo.url.
	ServerURL string
	// Poll is the Claim polling interval (default 500ms).
	Poll time.Duration
}

var _ proto.Server = (*Backend)(nil)

// Register records a Runner (the embedded Runner's row is updated in place) and returns its id.
func (b *Backend) Register(ctx context.Context, in proto.RunnerInfo) (string, error) {
	row := &store.RunnerRow{Name: in.Name, Executor: in.Executor, Labels: in.Labels, Version: in.Version, OS: in.OS, Arch: in.Arch,
		MaxConcurrency: in.MaxConcurrency, AllowShell: in.AllowShell, Status: in.Status, StatusDetail: in.StatusDetail}
	if in.Kind != "embedded" {
		return "", fmt.Errorf("only the embedded Runner can register in this release")
	}
	err := b.Store.Q().UpsertEmbeddedRunner(ctx, row, b.Now())
	return row.ID, err
}

// Claim waits up to wait for an eligible Job and returns its payload (nil when none appeared).
func (b *Backend) Claim(ctx context.Context, runnerID string, wait time.Duration) (*proto.JobPayload, error) {
	rn, err := b.Store.Q().RunnerByID(ctx, runnerID)
	if err != nil {
		return nil, err
	}
	poll := b.Poll
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	deadline := time.Now().Add(wait)
	for {
		j, r, err := b.Service.Claim(ctx, ClaimOptions{RunnerID: runnerID, Labels: rn.Labels, AllowShell: rn.AllowShell})
		if err != nil {
			return nil, err
		}
		if j != nil {
			return b.payload(ctx, j, r)
		}
		if time.Now().After(deadline) {
			return nil, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
}

func orderedMap(kv []KV) map[string]any {
	m := map[string]any{}
	for _, e := range kv {
		m[e[0]] = e[1]
	}
	return m
}

// payload renders the Job's stored templates against the Run context and mints the clone token.
func (b *Backend) payload(ctx context.Context, j *store.Job, r *store.Run) (*proto.JobPayload, error) {
	repo, err := b.Store.Q().RepoByID(ctx, r.RepoID)
	if err != nil {
		return nil, err
	}
	var sp ExecSpec
	if err := json.Unmarshal([]byte(j.Spec), &sp); err != nil {
		return nil, err
	}
	var sn struct {
		Event plan.Event `json:"event"`
	}
	_ = json.Unmarshal([]byte(r.SpecSnapshot), &sn)
	var inputs, matrix map[string]any
	_ = json.Unmarshal([]byte(r.Inputs), &inputs)
	_ = json.Unmarshal([]byte(j.Matrix), &matrix)
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = repo.Owner, repo.Name
	cfg.RepoURL = strings.TrimRight(b.ServerURL, "/") + "/" + repo.Owner + "/" + repo.Name
	rc := plan.Context(sn.Event, cfg, inputs, matrix)
	rc["run"] = map[string]any{"number": float64(r.Number), "id": r.ID, "trigger": r.Trigger}

	var notices = append([]string(nil), sp.Notices...)
	usedSecrets := false
	render := func(s string, ctxm map[string]any) string {
		out, sec, err := plan.Render(s, ctxm)
		usedSecrets = usedSecrets || sec
		if err != nil {
			return s
		}
		return out
	}
	// env: Pipeline < Job, each value may read the ones before it
	envCtx := map[string]any{}
	rc["env"] = envCtx
	jobEnv := map[string]string{}
	for _, e := range sp.Env {
		v := render(e[1], rc)
		jobEnv[e[0]], envCtx[e[0]] = v, v
	}
	steps := make([]proto.StepSpec, 0, len(sp.Steps))
	for i, st := range sp.Steps {
		senv := map[string]string{}
		stepCtx := map[string]any{}
		for k, v := range envCtx {
			stepCtx[k] = v
		}
		rcs := map[string]any{}
		for k, v := range rc {
			rcs[k] = v
		}
		rcs["env"] = stepCtx
		for _, e := range st.Env {
			v := render(e[1], rcs)
			senv[e[0]], stepCtx[e[0]] = v, v
		}
		wd := st.Workdir
		if wd == "" {
			wd = sp.Workdir
		}
		steps = append(steps, proto.StepSpec{Idx: i, Name: render(st.Name, rcs), Run: render(st.Run, rcs), Shell: sp.Shell, Env: senv,
			Workdir: render(wd, rcs), Timeout: st.Timeout, When: st.When, ContinueOnError: st.ContinueOnError})
	}
	if usedSecrets {
		notices = append(notices, "secrets are not available yet: secrets.* rendered as empty strings")
	}
	token, exp := b.MintJobToken(j.ID, repo.ID)
	ref := ""
	if r.Trigger == "pr" && strings.HasPrefix(r.Ref, "refs/pull/") {
		ref = r.Ref
	}
	rc["env"] = envCtx
	return &proto.JobPayload{
		JobID: j.ID, RunID: r.ID, RunNumber: r.Number, Attempt: j.Attempt, JobKey: j.Key, RepoOwner: repo.Owner, RepoName: repo.Name,
		CloneURL: strings.TrimRight(b.CloneBase, "/") + "/" + repo.Owner + "/" + repo.Name + ".git", CloneToken: token, TokenExpires: exp,
		SHA: r.SHA, Ref: r.Ref, FetchRefspec: ref, Depth: sp.Depth, Image: render(sp.Image, rc), Env: jobEnv, Steps: steps,
		CPUs: sp.CPUs, Memory: sp.Memory, Timeout: sp.Timeout, Labels: sp.Runner, Context: rc, Shell: sp.Shell, Executor: sp.Executor,
		Notices: notices, Services: []any{}, Secrets: map[string]string{},
	}, nil
}

// Start implements proto.Server.
func (b *Backend) Start(ctx context.Context, jobID string, timeout time.Duration) error {
	return b.StartJob(ctx, jobID, timeout)
}
