package docker

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// Label keys on every object we create (M13 §7.4).
const (
	LabelManaged  = "dev.clawhammer.managed"
	LabelInstance = "dev.clawhammer.instance"
	LabelJob      = "dev.clawhammer.job"
)

// Config tunes the executor.
type Config struct {
	InstanceID  string
	ServerURL   string // exposed as CLAWHAMMER_SERVER_URL
	TmpDir      string // checkouts live under <TmpDir>/<job>
	DefaultCPUs float64
	DefaultMem  int64
	MaxCPUs     float64 // 0 = no clamp
	MaxMem      int64
	// Storage receives Artifacts and caches (nil disables both with a log line).
	Storage ci.Storage
	// ServiceMemory caps each service container (default 512 MiB); ServiceWait is the readiness cap
	// per service (default 120 s) and ServicePoll the inspect interval (default 500 ms).
	ServiceMemory int64
	ServiceWait   time.Duration
	ServicePoll   time.Duration
	// ServiceSettle is how long a service without a healthcheck must stay running (default 1 s).
	ServiceSettle time.Duration
}

// Sink receives log lines and Step state changes.
type Sink interface {
	Line(step int, stream, text string)
	Step(u proto.StepUpdate)
}

// CISink is implemented by sinks that can report Artifacts and caches to the server.
// ReportSink is implemented by sinks that accept raw report files (M15).
type ReportSink interface {
	Reports(files []proto.ReportFile) error
}

type CISink interface {
	Artifact(a proto.ArtifactReport) error
	CacheCommit(c proto.CacheCommit) error
	CacheResults(rs []proto.CacheResult)
}

// Executor runs Jobs in containers.
type Executor struct {
	C   *Client
	Cfg Config
	// Checkout materialises the source (client.Checkout by default; tests replace it).
	Checkout func(ctx context.Context, o client.CheckoutOptions) error
}

const sleeper = `trap 'exit 0' TERM INT; while :; do sleep 3600 & wait $!; done`

func (e *Executor) labels(jobID string) Labels {
	return Labels{LabelManaged: "true", LabelInstance: e.Cfg.InstanceID, LabelJob: jobID}
}

func infra(reason string) proto.Result {
	return proto.Result{Conclusion: "failure", Infrastructure: true, Reason: reason}
}

// Run executes the Job and returns its result. Cancelling ctx cancels the Job (result "cancelled").
func (e *Executor) Run(ctx context.Context, p *proto.JobPayload, sink Sink) (res proto.Result) {
	say := func(format string, a ...any) { sink.Line(-1, "stdout", fmt.Sprintf(format, a...)) }
	for _, n := range p.Notices {
		say("%s", n)
	}
	name, vol := "cwh-job-"+p.JobID, "cwh-vol-"+p.JobID
	lab := e.labels(p.JobID)
	var netID, ctrID string
	var svcs []svcRef
	var svcMu sync.Mutex
	dumped := false
	started := false
	tmp := filepath.Join(e.Cfg.TmpDir, p.JobID+"-"+fmt.Sprint(p.Attempt))
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if ctrID != "" {
			if started {
				_ = e.C.ContainerStop(cctx, ctrID, 5*time.Second)
			}
			_ = e.C.ContainerRemove(cctx, ctrID)
		}
		svcMu.Lock()
		for _, sv := range svcs {
			_ = e.C.ContainerStop(cctx, sv.id, 2*time.Second)
			_ = e.C.ContainerRemove(cctx, sv.id)
		}
		svcMu.Unlock()
		if netID != "" {
			_ = e.C.NetworkRemove(cctx, netID)
		}
		_ = e.C.VolumeRemove(cctx, vol)
		_ = os.RemoveAll(tmp)
	}()
	var cacheRes []proto.CacheResult
	// Registered after the cleanup defer, so it runs first: the container still exists.
	defer func() {
		if res.Conclusion != "success" && len(svcs) > 0 && !dumped {
			e.dumpServiceLogs(&svcs, &svcMu, sink)
		}
		if started && ctrID != "" {
			e.finishCI(p, ctrID, res, cacheRes, sink, say)
		} else if len(cacheRes) > 0 {
			if cs, ok := sink.(CISink); ok {
				cs.CacheResults(cacheRes)
			}
		}
	}()
	cancelled := func() proto.Result { return proto.Result{Conclusion: "cancelled", Reason: "cancelled"} }

	// resources
	cpus, mem := e.Cfg.DefaultCPUs, e.Cfg.DefaultMem
	if p.CPUs > 0 {
		cpus = p.CPUs
	}
	if p.Memory != "" {
		if sz, err := model.ParseSize(p.Memory); err == nil {
			mem = sz.Bytes
		}
	}
	if e.Cfg.MaxCPUs > 0 && cpus > e.Cfg.MaxCPUs {
		say("requested %.2g CPUs, limited to %.2g by the Runner", cpus, e.Cfg.MaxCPUs)
		cpus = e.Cfg.MaxCPUs
	}
	if e.Cfg.MaxMem > 0 && mem > e.Cfg.MaxMem {
		say("requested %d MiB of memory, limited to %d MiB by the Runner", mem>>20, e.Cfg.MaxMem>>20)
		mem = e.Cfg.MaxMem
	}

	say("Set up job: image %s, %.2g CPUs, %d MiB", p.Image, cpus, mem>>20)
	var err error
	if netID, err = e.C.NetworkCreate(ctx, name, lab); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra("creating network: " + err.Error())
	}
	if err = e.C.VolumeCreate(ctx, vol, lab); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra("creating volume: " + err.Error())
	}
	if r, bad := e.pull(ctx, p.Image, say); bad {
		if ctx.Err() != nil {
			return cancelled()
		}
		return r
	}
	env := e.baseEnv(p)
	ctrID, err = e.C.ContainerCreate(ctx, ContainerSpec{Name: name, Image: p.Image, Cmd: []string{"/bin/sh", "-c", sleeper}, Env: env, WorkingDir: "/workspace",
		Labels: lab, Network: name, Volume: vol, Memory: mem, NanoCPUs: int64(cpus * 1e9), PidsLimit: 1024})
	if err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra("creating container: " + err.Error())
	}
	if len(p.Services) > 0 {
		if r, bad := e.startServices(ctx, p, name, lab, say, sink, &svcMu, &svcs); bad {
			dumped = true
			if ctx.Err() != nil {
				return cancelled()
			}
			return r
		}
	}
	say("checking out %s", short(p.SHA))
	co := e.Checkout
	if co == nil {
		co = client.Checkout
	}
	if err := co(ctx, client.CheckoutOptions{URL: p.CloneURL, Token: p.CloneToken, Dir: tmp, SHA: p.SHA, Ref: p.FetchRefspec, Depth: p.Depth}); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra("checkout: " + err.Error())
	}
	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(tarTree(pw, tmp)) }()
	if err := e.C.PutArchive(ctx, ctrID, "/workspace", pr); err != nil {
		_ = pr.CloseWithError(err)
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra("uploading the checkout: " + err.Error())
	}
	_ = os.RemoveAll(tmp)
	cacheRes = e.restoreCaches(ctx, ci.StorageFor(sink, e.Cfg.Storage), ctrID, p, say)
	if err := e.C.ContainerStart(ctx, ctrID); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		var a *APIError
		if errors.As(err, &a) && strings.Contains(strings.ToLower(a.Message), "executable file not found") {
			return proto.Result{Conclusion: "failure", Reason: "Job images must contain /bin/sh"}
		}
		return infra("starting container: " + err.Error())
	}
	started = true

	failed, timedOut := false, false
	for _, st := range p.Steps {
		if ctx.Err() != nil {
			return cancelled()
		}
		if !stepWanted(st.When, p.Context, failed) {
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "skipped"})
			continue
		}
		sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "running"})
		code, to, err := e.runStep(ctx, ctrID, p, st, env, sink)
		switch {
		case ctx.Err() != nil:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "cancelled"})
			return cancelled()
		case err != nil:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "failure", ExitCode: -1})
			return infra("exec: " + err.Error())
		case to:
			timedOut, failed = true, true
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "timed_out", ExitCode: -1})
			_ = e.C.ContainerKill(context.Background(), ctrID)
			// remaining Steps cannot run in a dead container
			for _, rest := range p.Steps[st.Idx+1:] {
				sink.Step(proto.StepUpdate{Idx: rest.Idx, Status: "completed", Conclusion: "skipped"})
			}
			return proto.Result{Conclusion: "timed_out", Reason: fmt.Sprintf("step %q timed out", st.Name)}
		case code == 0:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "success"})
		case st.ContinueOnError:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "failure", Ignored: true, ExitCode: code})
		default:
			failed = true
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "failure", ExitCode: code})
		}
	}
	_ = timedOut
	if failed {
		return proto.Result{Conclusion: "failure"}
	}
	return proto.Result{Conclusion: "success"}
}

func (e *Executor) pull(ctx context.Context, image string, say func(string, ...any)) (proto.Result, bool) {
	exists, _ := e.C.ImageExists(ctx, image)
	always := !strings.Contains(image, "@") && (!strings.Contains(image[strings.LastIndex(image, "/")+1:], ":") || strings.HasSuffix(image, ":latest"))
	if exists && !always {
		return proto.Result{}, false
	}
	say("pulling %s", image)
	err := e.C.ImagePull(ctx, image, func(s string) { say("  %s", s) })
	if err == nil {
		return proto.Result{}, false
	}
	var pe *PullError
	if errors.As(err, &pe) {
		if exists { // pull failed but a local copy exists
			say("warning: could not refresh %s (%s); using the local copy", image, pe.Msg)
			return proto.Result{}, false
		}
		if pe.Denied() {
			return proto.Result{Conclusion: "failure", Reason: "private registries are not supported yet: " + pe.Msg}, true
		}
		return proto.Result{Conclusion: "failure", Reason: "image not found: " + pe.Msg}, true
	}
	if exists {
		say("warning: could not refresh %s (%v); using the local copy", image, err)
		return proto.Result{}, false
	}
	return infra("pulling image: " + err.Error()), true
}

func (e *Executor) baseEnv(p *proto.JobPayload) []string {
	return BaseEnv(p, e.Cfg.ServerURL, "/workspace")
}

// BaseEnv is the CI and CLAWHAMMER_* environment every Step gets; workspace is the Job's working
// directory as the Step sees it (shared with the shell executor).
func BaseEnv(p *proto.JobPayload, serverURL, workspace string) []string {
	g, _ := p.Context["git"].(map[string]any)
	s := func(k string) string { v, _ := g[k].(string); return v }
	refName := s("branch")
	if refName == "" {
		refName = s("tag")
	}
	return []string{"CI=true", "CLAWHAMMER=true", "CLAWHAMMER_RUN_ID=" + p.RunID, fmt.Sprintf("CLAWHAMMER_RUN_NUMBER=%d", p.RunNumber), "CLAWHAMMER_JOB=" + p.JobKey,
		"CLAWHAMMER_SHA=" + p.SHA, "CLAWHAMMER_REF=" + p.Ref, "CLAWHAMMER_REF_NAME=" + refName, "CLAWHAMMER_REPOSITORY=" + p.RepoOwner + "/" + p.RepoName,
		"CLAWHAMMER_EVENT=" + s("event"), "CLAWHAMMER_ACTOR=" + s("actor"), "CLAWHAMMER_WORKSPACE=" + workspace, "CLAWHAMMER_SERVER_URL=" + serverURL}
}

// StepWanted evaluates a Step's `when` (shared with the shell executor).
func StepWanted(when string, ctx map[string]any, failed bool) bool {
	return stepWanted(when, ctx, failed)
}

// stepWanted evaluates a Step's `when`; without one the Step runs only while nothing failed.
func stepWanted(when string, ctx map[string]any, failed bool) bool {
	if strings.TrimSpace(when) == "" {
		return !failed
	}
	n, perr := expr.Parse(when)
	if perr != nil {
		return false
	}
	env := &expr.Env{Ctx: ctx, Open: map[string]bool{"vars": true, "secrets": true, "env": true},
		Status: func(name string) (bool, bool) {
			switch name {
			case "always":
				return true, true
			case "failure":
				return failed, true
			case "success":
				return !failed, true
			}
			return false, false
		}}
	v, err := expr.Eval(n, env)
	return err == nil && expr.Truthy(v)
}

func (e *Executor) runStep(ctx context.Context, ctr string, p *proto.JobPayload, st proto.StepSpec, base []string, sink Sink) (code int, timedOut bool, err error) {
	prefix, shell := "set -eu\n", "/bin/sh"
	if st.Shell == "bash" {
		prefix, shell = "set -euo pipefail\n", "bash"
	}
	env := append([]string(nil), base...)
	for k, v := range p.Env {
		env = append(env, k+"="+v)
	}
	for k, v := range st.Env {
		env = append(env, k+"="+v)
	}
	wd := "/workspace"
	if st.Workdir != "" {
		wd = st.Workdir
		if !strings.HasPrefix(wd, "/") {
			wd = "/workspace/" + wd
		}
	}
	id, err := e.C.ExecCreate(ctx, ctr, ExecSpec{Cmd: []string{shell, "-c", prefix + st.Run}, Env: env, WorkingDir: wd})
	if err != nil {
		return 0, false, err
	}
	sctx := ctx
	if st.Timeout != "" {
		if d, perr := model.ParseDuration(st.Timeout); perr == nil {
			var cancel context.CancelFunc
			sctx, cancel = context.WithTimeout(ctx, d.D)
			defer cancel()
		}
	}
	out := &splitWriter{sp: logs.Splitter{Emit: func(t string) { sink.Line(st.Idx, "stdout", t) }}}
	errw := &splitWriter{sp: logs.Splitter{Emit: func(t string) { sink.Line(st.Idx, "stderr", t) }}}
	err = e.C.ExecStart(sctx, id, out, errw)
	out.sp.Flush()
	errw.sp.Flush()
	if ctx.Err() != nil {
		return 0, false, nil
	}
	if sctx.Err() != nil {
		return 0, true, nil
	}
	if err != nil {
		return 0, false, err
	}
	for i := 0; i < 20; i++ {
		running, c, ierr := e.C.ExecInspect(ctx, id)
		if ierr != nil {
			return 0, false, ierr
		}
		if !running {
			if c == 127 && st.Shell == "bash" {
				sink.Line(st.Idx, "stderr", "hint: exit 127 can mean bash is not installed in this image; use shell: sh or an image with bash")
			}
			return c, false, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return 0, false, errors.New("exec did not finish")
}

type splitWriter struct{ sp logs.Splitter }

func (w *splitWriter) Write(b []byte) (int, error) { return w.sp.Write(b) }

// tarTree streams dir as a tar with directories 0777 and files 0666 (0777 when executable), so
// non-root images can write to /workspace.
func tarTree(w io.Writer, dir string) error {
	tw := tar.NewWriter(w)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if rel == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		h := &tar.Header{Name: filepath.ToSlash(rel), ModTime: info.ModTime()}
		switch {
		case d.IsDir():
			h.Typeflag, h.Mode, h.Name = tar.TypeDir, 0o777, h.Name+"/"
		case info.Mode()&fs.ModeSymlink != 0:
			t, err := os.Readlink(path)
			if err != nil {
				return err
			}
			h.Typeflag, h.Linkname, h.Mode = tar.TypeSymlink, t, 0o777
		case info.Mode().IsRegular():
			h.Typeflag, h.Size, h.Mode = tar.TypeReg, info.Size(), 0o666
			if info.Mode()&0o111 != 0 {
				h.Mode = 0o777
			}
		default:
			return nil
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(tw, f)
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return tw.Close()
}

// Sweep removes managed objects of this instance whose Job is not active (runs at start and every 10 minutes).
func (e *Executor) Sweep(ctx context.Context, active func(jobID string) bool) (removed int, err error) {
	sel := []string{LabelManaged + "=true", LabelInstance + "=" + e.Cfg.InstanceID}
	stale := func(l map[string]string) bool { return l[LabelInstance] == e.Cfg.InstanceID && !active(l[LabelJob]) }
	cs, err := e.C.ContainerList(ctx, sel...)
	if err != nil {
		return 0, err
	}
	for _, o := range cs {
		if stale(o.Labels) && e.C.ContainerRemove(ctx, o.ID) == nil {
			removed++
		}
	}
	ns, _ := e.C.NetworkList(ctx, sel...)
	for _, o := range ns {
		if stale(o.Labels) && e.C.NetworkRemove(ctx, o.ID) == nil {
			removed++
		}
	}
	vs, _ := e.C.VolumeList(ctx, sel...)
	for _, o := range vs {
		if stale(o.Labels) && e.C.VolumeRemove(ctx, o.Name) == nil {
			removed++
		}
	}
	return removed, nil
}

func short(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
