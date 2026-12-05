package run

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/secret"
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
	// Box decrypts Secrets at claim time; nil means Secrets are unavailable.
	Box *secret.Box
	// Blobs stores Artifacts and caches; Engine reads the Repository tree for hash_files().
	Blobs  blob.Store
	Engine *gitengine.Engine
	// Limits are the Artifact/cache quotas (zero value = defaults).
	Limits CILimits
	// Masker receives each claimed Job's decrypted values so logs are masked before storage; may be nil.
	Masker *secret.Masker

	fail failureState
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
	poll := b.Poll
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	deadline := time.Now().Add(wait)
	for {
		// Re-read every round: a disable or removal takes effect within one poll.
		rn, err := b.Store.Q().RunnerByID(ctx, runnerID)
		if err != nil {
			return nil, err
		}
		if rn.Kind != "embedded" {
			_ = b.Store.Q().TouchRunner(ctx, rn.ID, b.Now())
		}
		if !rn.Disabled && rn.Status != store.RunnerUnavailable {
			j, r, err := b.Service.Claim(ctx, ClaimOptions{RunnerID: runnerID, Labels: rn.Labels, AllowShell: rn.AllowShell, Executor: rn.Executor,
				Scope: rn.Scope, ScopeID: rn.ScopeID, MaxConcurrency: rn.MaxConcurrency})
			if err != nil {
				return nil, err
			}
			if j != nil {
				return b.payload(ctx, j, r, rn.Kind != "embedded")
			}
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
func (b *Backend) payload(ctx context.Context, j *store.Job, r *store.Run, remote bool) (*proto.JobPayload, error) {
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
	secVals, secNotices := b.resolveSecrets(ctx, repo, r, j, sp)
	notices = append(notices, secNotices...)
	rc["secrets"] = secVals
	rc["vars"] = b.variables(ctx, repo)
	render := func(s string, ctxm map[string]any) string {
		out, _, err := plan.Render(s, ctxm)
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
	var svcs []proto.ServiceSpec
	for _, sv := range sp.ServiceDecls {
		spec := proto.ServiceSpec{Name: sv.Name, Image: render(sv.Image, rc), Ports: sv.Ports, Command: sv.Command}
		if len(sv.Env) > 0 {
			spec.Env = map[string]string{}
			for _, e := range sv.Env {
				spec.Env[e[0]] = render(e[1], rc)
			}
		}
		if h := sv.Healthcheck; h != nil {
			spec.Healthcheck = &proto.HealthSpec{Command: h.Command, Interval: h.Interval, Retries: h.Retries}
		}
		svcs = append(svcs, spec)
	}
	arts, caches, ciNotices := b.planCI(ctx, repo, r, j, sp, sn.Event, rc)
	notices = append(notices, ciNotices...)
	token, exp := b.MintJobToken(j.ID, repo.ID)
	ref := ""
	if r.Trigger == "pr" && strings.HasPrefix(r.Ref, "refs/pull/") {
		ref = r.Ref
	}
	rc["env"] = envCtx
	return &proto.JobPayload{
		JobID: j.ID, RunID: r.ID, RunNumber: r.Number, Attempt: j.Attempt, JobKey: j.Key, RepoOwner: repo.Owner, RepoName: repo.Name,
		CloneURL: strings.TrimRight(b.cloneBase(remote), "/") + "/" + repo.Owner + "/" + repo.Name + ".git", CloneToken: token, TokenExpires: exp,
		SHA: r.SHA, Ref: r.Ref, FetchRefspec: ref, Depth: sp.Depth, Image: render(sp.Image, rc), Env: jobEnv, Steps: steps,
		CPUs: sp.CPUs, Memory: sp.Memory, Timeout: sp.Timeout, Labels: sp.Runner, Context: rc, Shell: sp.Shell, Executor: sp.Executor,
		Notices: notices, Services: svcs, ForkPR: r.HeadRepoID != "" && r.HeadRepoID != repo.ID, Secrets: secretStrings(secVals), Artifacts: arts, Caches: caches, Reports: reportSpecs(sp),
	}, nil
}

func secretStrings(m map[string]any) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k], _ = v.(string)
	}
	return out
}

// jobStrings lists every template string of a Job that may reference Secrets.
func jobStrings(sp ExecSpec) []string {
	out := []string{sp.Image, sp.Workdir}
	for _, sv := range sp.ServiceDecls {
		out = append(out, sv.Image)
		for _, e := range sv.Env {
			out = append(out, e[1])
		}
	}
	for _, e := range sp.Env {
		out = append(out, e[1])
	}
	for _, st := range sp.Steps {
		out = append(out, st.Name, st.Run, st.Workdir)
		for _, e := range st.Env {
			out = append(out, e[1])
		}
	}
	return out
}

// resolveSecrets decrypts only the Secrets the Job references (Repository wins over Owner),
// registers them with the masker and returns notices for undefined or withheld ones.
func (b *Backend) resolveSecrets(ctx context.Context, repo *domain.Repo, r *store.Run, j *store.Job, sp ExecSpec) (map[string]any, []string) {
	vals := map[string]any{}
	var names []string
	seen := map[string]bool{}
	for _, s := range jobStrings(sp) {
		for _, n := range plan.SecretNames(s) {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	if len(names) == 0 {
		return vals, nil
	}
	if r.Approval == store.ApprovalRequired {
		return vals, []string{"Secrets are withheld from this Run until it is approved"}
	}
	if r.Trigger == "push" && r.TriggerActorID == "" && repo.IsMirror {
		return vals, []string{"Secrets are not available to Runs triggered by a Mirror"}
	}
	if b.Policy != nil && r.TriggerActorID != "" {
		if ag, ok := b.Policy.AgentOf(ctx, r.TriggerActorID); ok {
			if p, err := b.Policy.Effective(ctx, repo.OwnerID, repo.ID, ag.Slug); err != nil || !policy.SecretsAllowed(p) {
				return vals, []string{"Secrets are not available to Runs triggered by an Agent (runs.secrets)"}
			}
		}
	}
	if b.Box == nil {
		return vals, []string{"secrets are not available: no master key is configured"}
	}
	var notices []string
	var plain []string
	for _, n := range names {
		row, err := b.Store.Q().GetSecret(ctx, store.ScopeRepo, repo.ID, n)
		if err != nil {
			row, err = b.Store.Q().GetSecret(ctx, store.ScopeOwner, repo.OwnerID, n)
		}
		if err != nil || row.Purpose != "pipeline" {
			notices = append(notices, "secret "+n+" is not defined")
			continue
		}
		v, err := b.Box.Open(row.ScopeKind, row.ScopeID, row.Name, row.Ciphertext, row.Nonce, row.KeyVersion)
		if err != nil {
			notices = append(notices, "secret "+n+" could not be decrypted")
			continue
		}
		vals[n] = v
		plain = append(plain, v)
	}
	if b.Masker != nil && len(plain) > 0 {
		b.Masker.Register(j.ID, plain)
	}
	return vals, notices
}

// variables returns the Owner's Variables overlaid with the Repository's.
func (b *Backend) variables(ctx context.Context, repo *domain.Repo) map[string]any {
	out := map[string]any{}
	for _, sc := range [][2]string{{store.ScopeOwner, repo.OwnerID}, {store.ScopeRepo, repo.ID}} {
		rows, err := b.Store.Q().ListVariables(ctx, sc[0], sc[1])
		if err != nil {
			continue
		}
		for _, v := range rows {
			out[v.Name] = v.Value
		}
	}
	return out
}

// Start implements proto.Server.
func (b *Backend) Start(ctx context.Context, jobID string, timeout time.Duration) error {
	return b.StartJob(ctx, jobID, timeout)
}

// cloneBase is where a Runner clones from: the loopback address for the embedded Runner, the public URL for remote ones.
func (b *Backend) cloneBase(remote bool) string {
	if remote && b.ServerURL != "" {
		return b.ServerURL
	}
	return b.CloneBase
}
