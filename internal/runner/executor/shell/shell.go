// Package shell is the opt-in shell executor (SPEC §3.2): it runs a Job's Steps as `sh -c` on the
// Runner's host, without a Sandbox. It is the only package allowed to import os/exec. Jobs get a
// clean environment, their own process group and a per-Job work directory that is deleted
// afterwards, and are never run for fork pull requests.
package shell

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// Warning is the first line of every shell Job's log (bold red).
const warningFmt = "\x1b[1;31mWARNING: this Job runs with the shell executor on the Runner's host, without a Sandbox, as OS user %s.\x1b[0m"

// ErrNotAllowed is returned by New without allow_shell.
var ErrNotAllowed = errors.New(`executor "shell" requires allow_shell = true`)

// Config configures the executor.
type Config struct {
	AllowShell bool
	WorkDir    string // Jobs live under <WorkDir>/<job>-<attempt>/
	ServerURL  string
	Storage    ci.Storage
	// KillGrace is the time between SIGTERM and SIGKILL (default 5 s).
	KillGrace time.Duration
}

// Executor runs Jobs on the host.
type Executor struct {
	Cfg Config
	// Checkout materialises the source (client.Checkout by default; tests replace it).
	Checkout func(ctx context.Context, o client.CheckoutOptions) error
}

// New refuses to build unless allow_shell is set.
func New(cfg Config) (*Executor, error) {
	if !cfg.AllowShell {
		return nil, ErrNotAllowed
	}
	if cfg.WorkDir == "" {
		return nil, errors.New("shell executor: work_dir is required")
	}
	return &Executor{Cfg: cfg}, nil
}

func (e *Executor) grace() time.Duration {
	if e.Cfg.KillGrace > 0 {
		return e.Cfg.KillGrace
	}
	return 5 * time.Second
}

func osUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	if n := os.Getenv("USER"); n != "" {
		return n
	}
	return "unknown"
}

// Run implements the Runner's executor interface.
func (e *Executor) Run(ctx context.Context, p *proto.JobPayload, sink docker.Sink) (res proto.Result) {
	say := func(format string, a ...any) { sink.Line(-1, "stdout", fmt.Sprintf(format, a...)) }
	say(warningFmt, osUser())
	for _, n := range p.Notices {
		say("%s", n)
	}
	if p.ForkPR {
		return proto.Result{Conclusion: "failure", Reason: "shell executor is not allowed for fork pull requests"}
	}
	say("Set up job: shell executor (image and resources are ignored)")
	root := filepath.Join(e.Cfg.WorkDir, fmt.Sprintf("%s-%d", p.JobID, p.Attempt))
	ws, home, tmp := filepath.Join(root, "workspace"), filepath.Join(root, "home"), filepath.Join(root, "tmp")
	defer func() { _ = os.RemoveAll(root) }()
	for _, d := range []string{ws, home, tmp} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return proto.Result{Conclusion: "failure", Infrastructure: true, Reason: "creating work directory: " + err.Error()}
		}
	}
	cancelled := func() proto.Result { return proto.Result{Conclusion: "cancelled", Reason: "cancelled"} }
	short := p.SHA
	if len(short) > 7 {
		short = short[:7]
	}
	say("checking out %s", short)
	co := e.Checkout
	if co == nil {
		co = client.Checkout
	}
	if err := co(ctx, client.CheckoutOptions{URL: p.CloneURL, Token: p.CloneToken, Dir: ws, SHA: p.SHA, Ref: p.FetchRefspec, Depth: p.Depth}); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return proto.Result{Conclusion: "failure", Infrastructure: true, Reason: "checkout: " + err.Error()}
	}

	// Cache and Artifact paths must be inside the workspace; others are dropped with a notice.
	pp := *p
	pp.Caches = append([]proto.CachePlan(nil), p.Caches...)
	for i := range pp.Caches {
		pp.Caches[i].Paths = e.insideWorkspace(pp.Caches[i].Paths, say)
	}
	pp.Artifacts = append([]proto.ArtifactSpec(nil), p.Artifacts...)
	for i := range pp.Artifacts {
		pp.Artifacts[i].Paths = e.insideWorkspace(pp.Artifacts[i].Paths, say)
	}
	st := ci.StorageFor(sink, e.Cfg.Storage)
	cacheRes := docker.RestoreCaches(ctx, &pp, st != nil, func(c context.Context, key string) (int64, error) { return e.restore(c, st, root, key) }, say)
	defer func() {
		docker.FinishCI(&pp, fsFetch(ws), st, res, cacheRes, sink, say)
	}()

	base := docker.BaseEnv(p, e.Cfg.ServerURL, ws)
	base = append(base, "PATH="+os.Getenv("PATH"), "LANG="+envOr("LANG", "C.UTF-8"), "TMPDIR="+tmp, "HOME="+home)
	failed := false
	for _, st := range p.Steps {
		if ctx.Err() != nil {
			return cancelled()
		}
		if !docker.StepWanted(st.When, p.Context, failed) {
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "skipped"})
			continue
		}
		sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "running"})
		code, timedOut, err := e.runStep(ctx, ws, p, st, base, sink)
		switch {
		case ctx.Err() != nil:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "cancelled"})
			return cancelled()
		case err != nil:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "failure", ExitCode: -1})
			return proto.Result{Conclusion: "failure", Infrastructure: true, Reason: "exec: " + err.Error()}
		case timedOut:
			sink.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "timed_out", ExitCode: -1})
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
	if failed {
		return proto.Result{Conclusion: "failure"}
	}
	return proto.Result{Conclusion: "success"}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// insideWorkspace keeps patterns that resolve inside /workspace.
func (e *Executor) insideWorkspace(paths []string, say func(string, ...any)) []string {
	var out []string
	for _, p := range paths {
		abs := ci.Absolutize(p)
		if abs == ci.Workspace || strings.HasPrefix(abs, ci.Workspace+"/") {
			out = append(out, p)
			continue
		}
		say("path %q ignored: the shell executor only allows paths inside the workspace", p)
	}
	return out
}

// restore extracts a cache into the virtual root (entries live under "workspace/").
func (e *Executor) restore(ctx context.Context, st ci.Storage, root, blobKey string) (int64, error) {
	rc, err := st.Open(ctx, blobKey, 0, -1)
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	cr := &countReader{r: rc}
	_, err = ci.ExtractTarZstdFiltered(cr, root, func(name string) bool { return strings.HasPrefix(name, "workspace/") || name == "workspace" })
	return cr.n, err
}

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

type splitWriter struct{ sp logs.Splitter }

func (w *splitWriter) Write(b []byte) (int, error) { return w.sp.Write(b) }

func (e *Executor) runStep(ctx context.Context, ws string, p *proto.JobPayload, st proto.StepSpec, base []string, sink docker.Sink) (code int, timedOut bool, err error) {
	prefix, shell := "set -eu\n", "sh"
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
	dir := ws
	if st.Workdir != "" {
		wd := st.Workdir
		if strings.HasPrefix(wd, "/workspace/") {
			wd = strings.TrimPrefix(wd, "/workspace/")
		}
		dir = filepath.Join(ws, filepath.FromSlash(path.Clean("/"+wd)))
		if rel, rerr := filepath.Rel(ws, dir); rerr != nil || strings.HasPrefix(rel, "..") {
			return 0, false, errors.New("workdir escapes the workspace")
		}
		_ = os.MkdirAll(dir, 0o755)
	}
	sctx := ctx
	if st.Timeout != "" {
		if d, perr := model.ParseDuration(st.Timeout); perr == nil {
			var cancel context.CancelFunc
			sctx, cancel = context.WithTimeout(ctx, d.D)
			defer cancel()
		}
	}
	cmd := exec.Command(shell, "-c", prefix+st.Run)
	cmd.Dir, cmd.Env = dir, env
	out := &splitWriter{sp: logs.Splitter{Emit: func(t string) { sink.Line(st.Idx, "stdout", t) }}}
	errw := &splitWriter{sp: logs.Splitter{Emit: func(t string) { sink.Line(st.Idx, "stderr", t) }}}
	cmd.Stdout, cmd.Stderr = out, errw
	cmd.WaitDelay = 2 * time.Second
	setProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return 127, false, nil
		}
		return 0, false, err
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // cancellation or timeout: SIGTERM the group, SIGKILL after the grace period
		defer wg.Done()
		select {
		case <-done:
		case <-sctx.Done():
			signalGroup(cmd, false)
			select {
			case <-done:
			case <-time.After(e.grace()):
				signalGroup(cmd, true)
			}
		}
	}()
	werr := cmd.Wait()
	close(done)
	wg.Wait()
	out.sp.Flush()
	errw.sp.Flush()
	if ctx.Err() != nil {
		return 0, false, nil
	}
	if sctx.Err() != nil {
		return 0, true, nil
	}
	if werr != nil {
		var ee *exec.ExitError
		if errors.As(werr, &ee) {
			if ee.ExitCode() == 127 && st.Shell == "bash" {
				sink.Line(st.Idx, "stderr", "hint: exit 127 can mean bash is not installed on this Runner; use shell: sh")
			}
			return ee.ExitCode(), false, nil
		}
		return 0, false, werr
	}
	return 0, false, nil
}

// Sweep removes work directories of Jobs that are no longer active (left by a crashed Runner).
func (e *Executor) Sweep(_ context.Context, active func(jobID string) bool) (int, error) {
	ents, err := os.ReadDir(e.Cfg.WorkDir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range ents {
		name := d.Name()
		if i := strings.LastIndex(name, "-"); d.IsDir() && i > 0 && !active(name[:i]) {
			if os.RemoveAll(filepath.Join(e.Cfg.WorkDir, name)) == nil {
				n++
			}
		}
	}
	return n, nil
}

// fsFetch serves container-style archive requests from the host workspace: /workspace/x is ws/x.
func fsFetch(ws string) ci.ArchiveFunc {
	return func(_ context.Context, p string) (io.ReadCloser, error) {
		var host string
		switch {
		case p == ci.Workspace:
			host = ws
		case strings.HasPrefix(p, ci.Workspace+"/"):
			host = filepath.Join(ws, filepath.FromSlash(strings.TrimPrefix(p, ci.Workspace+"/")))
		default:
			return nil, ci.ErrNoPath
		}
		if _, err := os.Lstat(host); err != nil {
			return nil, ci.ErrNoPath
		}
		pr, pw := io.Pipe()
		go func() { pw.CloseWithError(writeTree(pw, host, path.Base(p))) }()
		return pr, nil
	}
}

func writeTree(w io.Writer, host, base string) error {
	tw := tar.NewWriter(w)
	err := filepath.WalkDir(host, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // vanished files are skipped
		}
		fi, err := os.Lstat(p)
		if err != nil {
			return nil
		}
		link := ""
		if fi.Mode()&os.ModeSymlink != 0 {
			link, _ = os.Readlink(p)
		}
		h, err := tar.FileInfoHeader(fi, link)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(host, p)
		h.Name = path.Join(base, filepath.ToSlash(rel))
		if rel == "." {
			h.Name = base
		}
		h.Uname, h.Gname = "", ""
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if fi.Mode().IsRegular() {
			f, err := os.Open(p)
			if err != nil {
				return nil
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
