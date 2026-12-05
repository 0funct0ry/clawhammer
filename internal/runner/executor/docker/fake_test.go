package docker

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"sort"
	"strings"
	"sync"
	"testing"
)

// fakeDaemon speaks the subset of the Engine API the client uses.
type fakeDaemon struct {
	mu         sync.Mutex
	t          *testing.T
	calls      []string
	created    map[string]any
	archive    []byte
	archivePth string
	puts       []archivePut                // every PUT /archive in order
	tree       map[string]string           // absolute path -> content served by GET /archive
	creates    []map[string]any            // every container create body, with its "name" query added
	svcState   map[string][]map[string]any // service name -> successive State documents (last one repeats)
	svcPolls   map[string]int
	svcLogs    map[string]string // service name -> log text served by GET /logs
	stopped    []string
	removed    []string
	apiVersion string
	osType     string
	pullErr    string
	execOut    func(w io.Writer)
	execExit   int
	// per-exec behaviour for executor tests: keyed by 1-based exec number; falls back to execOut/execExit
	execPlan  map[int]execBehaviour
	execs     []map[string]any // bodies of every ExecCreate
	failNet   bool
	startFail string
	objects   map[string][]map[string]any // kind → listed objects
}

type execBehaviour struct {
	out   func(w io.Writer)
	exit  int
	block bool // never finish (until the request is cancelled)
}

func newFake(t *testing.T) (*fakeDaemon, *Client) {
	f := &fakeDaemon{t: t, apiVersion: "1.43", osType: "linux", objects: map[string][]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c, err := New("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	return f, c
}

func execNum(p string) int {
	var n int
	_, _ = fmt.Sscanf(strings.TrimPrefix(p, "/exec/exec"), "%d", &n)
	return n
}

func (f *fakeDaemon) behaviour(n int) execBehaviour {
	if b, ok := f.execPlan[n]; ok {
		return b
	}
	return execBehaviour{out: f.execOut, exit: f.execExit}
}

func frame(w io.Writer, stream byte, s string) {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(s)))
	_, _ = w.Write(h)
	_, _ = w.Write([]byte(s))
}

func (f *fakeDaemon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/"+APIVersion)
	f.calls = append(f.calls, r.Method+" "+p)
	js := func(v any) { w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(v) }
	switch {
	case p == "/_ping":
		_, _ = io.WriteString(w, "OK")
	case p == "/version":
		js(map[string]string{"Version": "27.0", "ApiVersion": f.apiVersion, "Os": "linux", "Arch": "arm64"})
	case p == "/info":
		js(map[string]string{"OSType": f.osType, "Architecture": "aarch64"})
	case strings.HasPrefix(p, "/images/") && strings.HasSuffix(p, "/json"):
		if strings.Contains(p, "present") {
			js(map[string]string{"Id": "sha256:1"})
		} else {
			w.WriteHeader(404)
			js(map[string]string{"message": "No such image"})
		}
	case p == "/images/create":
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"Pulling from library/alpine","id":"3.20"}`+"\n")
		if f.pullErr != "" {
			_, _ = io.WriteString(w, `{"error":"`+f.pullErr+`"}`+"\n")
		}
		_, _ = io.WriteString(w, `{"status":"Download complete","id":"abc"}`+"\n")
	case p == "/networks/create":
		if f.failNet {
			w.WriteHeader(500)
			js(map[string]string{"message": "network boom"})
			return
		}
		w.WriteHeader(201)
		js(map[string]string{"Id": "net1"})
	case p == "/volumes/create":
		w.WriteHeader(201)
		js(map[string]string{"Name": "v"})
	case p == "/containers/create":
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		name := r.URL.Query().Get("name")
		b["name"] = name
		f.creates = append(f.creates, b)
		id := "ctr1"
		if strings.HasPrefix(name, "cwh-svc-") {
			id = "svc:" + name[strings.LastIndex(name, "-")+1:]
		} else {
			f.created = b
		}
		w.WriteHeader(201)
		js(map[string]string{"Id": id})
	case strings.HasPrefix(p, "/containers/svc:") && strings.HasSuffix(p, "/json"):
		name := strings.TrimSuffix(strings.TrimPrefix(p, "/containers/svc:"), "/json")
		st := f.svcState[name]
		if len(st) == 0 {
			st = []map[string]any{{"Running": true, "Status": "running"}}
		}
		i := f.svcPolls[name]
		if i >= len(st) {
			i = len(st) - 1
		}
		if f.svcPolls == nil {
			f.svcPolls = map[string]int{}
		}
		f.svcPolls[name]++
		js(map[string]any{"State": st[i]})
	case strings.HasPrefix(p, "/containers/svc:") && strings.HasSuffix(p, "/logs"):
		name := strings.TrimSuffix(strings.TrimPrefix(p, "/containers/svc:"), "/logs")
		w.Header().Set("Content-Type", "application/vnd.docker.raw-stream")
		w.WriteHeader(200)
		frame(w, 1, f.svcLogs[name])
	case strings.HasSuffix(p, "/start") && strings.HasPrefix(p, "/containers/"):
		if f.startFail != "" {
			w.WriteHeader(400)
			js(map[string]string{"message": f.startFail})
			return
		}
		w.WriteHeader(204)
	case strings.HasSuffix(p, "/stop") || strings.HasSuffix(p, "/kill"):
		f.stopped = append(f.stopped, p)
		w.WriteHeader(204)
	case strings.HasPrefix(p, "/containers/") && strings.HasSuffix(p, "/archive") && r.Method == "GET":
		f.serveArchive(w, r.URL.Query().Get("path"))
	case strings.HasPrefix(p, "/containers/") && strings.HasSuffix(p, "/archive"):
		f.archive, _ = io.ReadAll(r.Body)
		f.archivePth = r.URL.Query().Get("path")
		f.puts = append(f.puts, archivePut{f.archivePth, f.archive})
		w.WriteHeader(200)
	case strings.HasSuffix(p, "/exec") && r.Method == "POST":
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.execs = append(f.execs, b)
		w.WriteHeader(201)
		js(map[string]string{"Id": fmt.Sprintf("exec%d", len(f.execs))})
	case strings.HasPrefix(p, "/exec/") && strings.HasSuffix(p, "/start"):
		n := execNum(p)
		b := f.behaviour(n)
		w.Header().Set("Content-Type", "application/vnd.docker.raw-stream")
		w.WriteHeader(200)
		if b.out != nil {
			b.out(w)
		}
		if b.block {
			w.(http.Flusher).Flush()
			f.mu.Unlock()
			<-r.Context().Done()
			f.mu.Lock()
		}
	case strings.HasPrefix(p, "/exec/") && strings.HasSuffix(p, "/json"):
		js(map[string]any{"Running": false, "ExitCode": f.behaviour(execNum(p)).exit})
	case p == "/containers/json":
		js(f.objects["containers"])
	case p == "/networks" && r.Method == "GET":
		js(f.objects["networks"])
	case p == "/volumes" && r.Method == "GET":
		js(map[string]any{"Volumes": f.objects["volumes"]})
	case r.Method == "DELETE":
		f.removed = append(f.removed, p)
		if strings.Contains(p, "gone") {
			w.WriteHeader(404)
			js(map[string]string{"message": "no such object"})
			return
		}
		w.WriteHeader(204)
	default:
		w.WriteHeader(404)
		js(map[string]string{"message": "unhandled " + p})
	}
}

type archivePut struct {
	path string
	data []byte
}

// serveArchive answers GET /containers/{id}/archive like dockerd: a tar whose names are relative to the parent of path.
func (f *fakeDaemon) serveArchive(w http.ResponseWriter, p string) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	found := false
	var names []string
	for n := range f.tree {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if n != p && !strings.HasPrefix(n, p+"/") {
			continue
		}
		found = true
		rel := path.Join(path.Base(p), strings.TrimPrefix(strings.TrimPrefix(n, p), "/"))
		c := f.tree[n]
		_ = tw.WriteHeader(&tar.Header{Name: rel, Typeflag: tar.TypeReg, Size: int64(len(c)), Mode: 0o644})
		_, _ = tw.Write([]byte(c))
	}
	if !found {
		w.WriteHeader(404)
		_, _ = io.WriteString(w, `{"message":"no such file"}`)
		return
	}
	_ = tw.Close()
	w.WriteHeader(200)
	_, _ = w.Write(buf.Bytes())
}
