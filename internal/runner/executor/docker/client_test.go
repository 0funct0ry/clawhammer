package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

var ctx = context.Background()

func TestCheckVersionGatingAndArch(t *testing.T) {
	f, c := newFake(t)
	arch, err := c.Check(ctx)
	if err != nil || arch != "arm64" {
		t.Fatalf("%q %v", arch, err)
	}
	f.apiVersion = "1.40"
	if _, err := c.Check(ctx); err == nil || !strings.Contains(err.Error(), "too old") {
		t.Fatalf("old API must be refused: %v", err)
	}
	f.apiVersion, f.osType = "1.41", "windows"
	if _, err := c.Check(ctx); err == nil || !strings.Contains(err.Error(), "Linux") {
		t.Fatalf("windows must be refused: %v", err)
	}
}

func TestTLSRefused(t *testing.T) {
	if _, err := New("https://host:2376"); err == nil || !strings.Contains(err.Error(), "TLS") {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_TLS_VERIFY", "1")
	if _, err := New("tcp://host:2375"); err == nil {
		t.Fatal("DOCKER_TLS_VERIFY must be refused")
	}
}

func TestDetectHostOrder(t *testing.T) {
	env := map[string]string{"DOCKER_HOST": "unix:///custom.sock", "XDG_RUNTIME_DIR": "/run/user/1000"}
	have := map[string]bool{}
	get := func(k string) string { return env[k] }
	ex := func(p string) bool { return have[p] }
	if h, _ := DetectHost("/cfg.sock", get, func(string) bool { return true }, "/home/u"); h != "/cfg.sock" {
		t.Fatal("configured wins", h)
	}
	have["/custom.sock"] = true
	if h, _ := DetectHost("", get, ex, "/home/u"); h != "unix:///custom.sock" {
		t.Fatal("DOCKER_HOST next", h)
	}
	delete(env, "DOCKER_HOST")
	have = map[string]bool{"/run/user/1000/podman/podman.sock": true, "/home/u/.colima/default/docker.sock": true}
	if h, _ := DetectHost("", get, ex, "/home/u"); h != "/run/user/1000/podman/podman.sock" {
		t.Fatal("rootless podman before colima", h)
	}
	have = map[string]bool{"/home/u/.colima/default/docker.sock": true}
	if h, _ := DetectHost("", get, ex, "/home/u"); h != "/home/u/.colima/default/docker.sock" {
		t.Fatal("colima", h)
	}
	have = map[string]bool{}
	h, tried := DetectHost("", get, ex, "/home/u")
	if h != "" || len(tried) < 5 || tried[0] != "/var/run/docker.sock" {
		t.Fatalf("%q %v", h, tried)
	}
	if h, _ := DetectHost("tcp://10.0.0.1:2375", get, ex, ""); h != "tcp://10.0.0.1:2375" {
		t.Fatal("tcp needs no socket file", h)
	}
}

func TestHardenedContainerCreate(t *testing.T) {
	f, c := newFake(t)
	id, err := c.ContainerCreate(ctx, ContainerSpec{Name: "cwh-job-1", Image: "alpine:3.20", Cmd: []string{"sleep", "infinity"}, Env: []string{"CI=true"}, WorkingDir: "/workspace",
		Labels: Labels{"dev.clawhammer.managed": "true"}, Network: "cwh-job-1", Volume: "cwh-vol-1", Memory: 768 << 20, NanoCPUs: 1e9, PidsLimit: 1024})
	if err != nil || id != "ctr1" {
		t.Fatal(id, err)
	}
	h := f.created["HostConfig"].(map[string]any)
	if h["Init"] != true || h["Privileged"] != false || h["PidsLimit"] != float64(1024) || h["Memory"] != h["MemorySwap"] || h["NetworkMode"] != "cwh-job-1" {
		t.Fatalf("hardening lost: %v", h)
	}
	if so := h["SecurityOpt"].([]any); len(so) != 1 || so[0] != "no-new-privileges" {
		t.Fatalf("%v", so)
	}
	binds := h["Binds"].([]any)
	if len(binds) != 1 || binds[0] != "cwh-vol-1:/workspace" {
		t.Fatalf("only the named volume may be mounted: %v", binds)
	}
	for _, bad := range []string{"docker.sock", "/var/run", "Mounts", "PidMode", "IpcMode"} {
		b, _ := json.Marshal(f.created)
		if strings.Contains(string(b), bad) {
			t.Fatalf("unexpected %q in the create body", bad)
		}
	}
	if f.created["Labels"].(map[string]any)["dev.clawhammer.managed"] != "true" {
		t.Fatal("labels")
	}
}

func TestPullAndDenied(t *testing.T) {
	f, c := newFake(t)
	var lines []string
	if err := c.ImagePull(ctx, "alpine:3.20", func(s string) { lines = append(lines, s) }); err != nil || len(lines) != 2 {
		t.Fatalf("%v %v", lines, err)
	}
	f.pullErr = "pull access denied for private/img, repository does not exist or may require authorization"
	err := c.ImagePull(ctx, "private/img:1", nil)
	pe, ok := err.(*PullError)
	if !ok || !pe.Denied() {
		t.Fatalf("%v", err)
	}
	if ok, _ := c.ImageExists(ctx, "present:1"); !ok {
		t.Fatal("present")
	}
	if ok, _ := c.ImageExists(ctx, "missing:1"); ok {
		t.Fatal("missing")
	}
}

func TestArchiveExecDemuxAndExit(t *testing.T) {
	f, c := newFake(t)
	if err := c.PutArchive(ctx, "ctr1", "/workspace", strings.NewReader("TARDATA")); err != nil || string(f.archive) != "TARDATA" || f.archivePth != "/workspace" {
		t.Fatalf("%q %q %v", f.archive, f.archivePth, err)
	}
	f.execOut = func(w io.Writer) {
		frame(w, 1, "out1\n")
		frame(w, 2, "err1\n")
		frame(w, 1, "out2")
	}
	f.execExit = 3
	id, err := c.ExecCreate(ctx, "ctr1", ExecSpec{Cmd: []string{"/bin/sh", "-c", "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if id != "exec1" {
		t.Fatal(id)
	}
	var so, se bytes.Buffer
	if err := c.ExecStart(ctx, id, &so, &se); err != nil {
		t.Fatal(err)
	}
	if so.String() != "out1\nout2" || se.String() != "err1\n" {
		t.Fatalf("demux: %q %q", so.String(), se.String())
	}
	if running, code, err := c.ExecInspect(ctx, id); err != nil || running || code != 3 {
		t.Fatal(running, code, err)
	}
}

func TestListRemoveAndMissingIsFine(t *testing.T) {
	f, c := newFake(t)
	f.objects["containers"] = []map[string]any{{"Id": "c1", "Names": []string{"/cwh-job-1"}, "Labels": map[string]string{"dev.clawhammer.job": "1"}}}
	f.objects["networks"] = []map[string]any{{"Id": "n1", "Name": "cwh-job-1", "Labels": map[string]string{"dev.clawhammer.job": "1"}}}
	f.objects["volumes"] = []map[string]any{{"Name": "cwh-vol-1", "Labels": map[string]string{"dev.clawhammer.job": "1"}}}
	cs, err := c.ContainerList(ctx, "dev.clawhammer.managed=true")
	if err != nil || len(cs) != 1 || cs[0].Name != "cwh-job-1" || cs[0].Labels["dev.clawhammer.job"] != "1" {
		t.Fatalf("%v %v", cs, err)
	}
	if ns, _ := c.NetworkList(ctx, "x=y"); len(ns) != 1 {
		t.Fatal(ns)
	}
	if vs, _ := c.VolumeList(ctx, "x=y"); len(vs) != 1 {
		t.Fatal(vs)
	}
	for _, err := range []error{c.ContainerRemove(ctx, "gone"), c.NetworkRemove(ctx, "gone"), c.VolumeRemove(ctx, "gone"), c.ContainerStop(ctx, "ctr1", 5*time.Second), c.ContainerKill(ctx, "ctr1")} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestDemuxStopsCleanlyOnTruncation(t *testing.T) {
	var so, se bytes.Buffer
	var b bytes.Buffer
	frame(&b, 1, "hello")
	if err := Demux(&b, &so, &se); err != nil || so.String() != "hello" {
		t.Fatal(err, so.String())
	}
}
