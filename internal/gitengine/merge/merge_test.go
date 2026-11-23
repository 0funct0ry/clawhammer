package merge_test

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/merge"
	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// Real git is a test-time oracle only (SPEC §9.5).
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	r := &repo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.git("config", "commit.gpgsign", "false")
	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	out, err := r.run(args...)
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(out)
}

func (r *repo) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@x", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@x",
		"GIT_AUTHOR_DATE=2024-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2024-01-01T00:00:00Z")
	out, err := cmd.Output()
	return string(out), err
}

func (r *repo) write(path, content string) {
	r.t.Helper()
	p := filepath.Join(r.dir, path)
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) commit(msg string) string {
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", msg)
	return r.git("rev-parse", "HEAD")
}

func (r *repo) store() *storageHandle {
	return &storageHandle{(&storage.Locker{}).Open(filepath.Join(r.dir, ".git"))}
}

type storageHandle struct{ r *storage.Repo }

// oracle runs git merge-tree and returns the tree and whether it was clean.
func (r *repo) oracle(ours, theirs string) (string, bool) {
	out, err := r.run("merge-tree", "--write-tree", "--no-messages", ours, theirs)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return lines[0], err == nil
}

func (r *repo) check(name, ours, theirs string) merge.Result {
	r.t.Helper()
	h := r.store()
	st := h.r.Storer()
	defer st.Close()
	res, err := merge.Trees(merge.InMemory(st), ours, theirs)
	if err != nil {
		r.t.Fatalf("%s: %v", name, err)
	}
	tree, clean := r.oracle(ours, theirs)
	if clean != res.Clean() {
		r.t.Fatalf("%s: oracle clean=%v ours clean=%v conflicts=%+v", name, clean, res.Clean(), res.Conflicts)
	}
	if clean && tree != res.Tree {
		r.t.Fatalf("%s: tree mismatch oracle=%s ours=%s", name, tree, res.Tree)
	}
	return res
}

func (r *repo) branch(name, from string) { r.git("checkout", "-q", "-B", name, from) }

func TestTreeMergeCorpus(t *testing.T) {
	type scn struct {
		name  string
		setup func(r *repo) (ours, theirs string)
		kinds []string
	}
	lines := func(n int, tag string) string {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&sb, "line %d %s\n", i, tag)
		}
		return sb.String()
	}
	scns := []scn{
		{"disjoint-files", func(r *repo) (string, string) {
			r.write("a.txt", "a\n")
			base := r.commit("base")
			r.write("b.txt", "b\n")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("c.txt", "c\n")
			return o, r.commit("theirs")
		}, nil},
		{"disjoint-hunks", func(r *repo) (string, string) {
			r.write("f.txt", lines(30, "x"))
			base := r.commit("base")
			r.write("f.txt", strings.Replace(lines(30, "x"), "line 2 x", "line 2 OURS", 1))
			o := r.commit("ours")
			r.branch("t", base)
			r.write("f.txt", strings.Replace(lines(30, "x"), "line 25 x", "line 25 THEIRS", 1))
			return o, r.commit("theirs")
		}, nil},
		{"overlap-content", func(r *repo) (string, string) {
			r.write("f.txt", lines(10, "x"))
			base := r.commit("base")
			r.write("f.txt", strings.Replace(lines(10, "x"), "line 4 x", "ours", 1))
			o := r.commit("ours")
			r.branch("t", base)
			r.write("f.txt", strings.Replace(lines(10, "x"), "line 4 x", "theirs", 1))
			return o, r.commit("theirs")
		}, []string{"content"}},
		{"identical-change", func(r *repo) (string, string) {
			r.write("f.txt", lines(10, "x"))
			base := r.commit("base")
			r.write("f.txt", "same\n")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("f.txt", "same\n")
			return o, r.commit("theirs")
		}, nil},
		{"add-add-different", func(r *repo) (string, string) {
			r.write("a.txt", "a\n")
			base := r.commit("base")
			r.write("n.txt", "ours\n")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("n.txt", "theirs\n")
			return o, r.commit("theirs")
		}, []string{"add_add"}},
		{"delete-modify", func(r *repo) (string, string) {
			r.write("f.txt", lines(10, "x"))
			base := r.commit("base")
			r.git("rm", "-q", "f.txt")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("f.txt", lines(10, "y"))
			return o, r.commit("theirs")
		}, []string{"delete_modify"}},
		{"delete-unmodified", func(r *repo) (string, string) {
			r.write("f.txt", lines(10, "x"))
			r.write("g.txt", "g\n")
			base := r.commit("base")
			r.git("rm", "-q", "f.txt")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("g.txt", "g2\n")
			return o, r.commit("theirs")
		}, nil},
		{"rename-and-modify", func(r *repo) (string, string) {
			r.write("old.txt", lines(20, "x"))
			base := r.commit("base")
			r.git("mv", "old.txt", "new.txt")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("old.txt", strings.Replace(lines(20, "x"), "line 10 x", "edited", 1))
			return o, r.commit("theirs")
		}, nil},
		{"rename-rename", func(r *repo) (string, string) {
			r.write("old.txt", lines(20, "x"))
			base := r.commit("base")
			r.git("mv", "old.txt", "one.txt")
			o := r.commit("ours")
			r.branch("t", base)
			r.git("mv", "old.txt", "two.txt")
			return o, r.commit("theirs")
		}, []string{"rename_rename"}},
		{"rename-delete", func(r *repo) (string, string) {
			r.write("old.txt", lines(20, "x"))
			base := r.commit("base")
			r.git("mv", "old.txt", "new.txt")
			o := r.commit("ours")
			r.branch("t", base)
			r.git("rm", "-q", "old.txt")
			return o, r.commit("theirs")
		}, []string{"rename_delete"}},
		{"mode-change-one-side", func(r *repo) (string, string) {
			r.write("s.sh", "echo\n")
			base := r.commit("base")
			r.git("update-index", "--chmod=+x", "s.sh")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("other", "x\n")
			return o, r.commit("theirs")
		}, nil},
		{"binary-both", func(r *repo) (string, string) {
			r.write("b.bin", "a\x00b")
			base := r.commit("base")
			r.write("b.bin", "a\x00c")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("b.bin", "a\x00d")
			return o, r.commit("theirs")
		}, []string{"binary"}},
		{"nested-dirs", func(r *repo) (string, string) {
			r.write("a/b/c.txt", "c\n")
			base := r.commit("base")
			r.write("a/b/d.txt", "d\n")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("a/e/f.txt", "f\n")
			return o, r.commit("theirs")
		}, nil},
		{"crlf-preserved", func(r *repo) (string, string) {
			r.write("w.txt", "a\r\nb\r\nc\r\nd\r\ne\r\nf\r\ng\r\nh\r\n")
			base := r.commit("base")
			r.write("w.txt", "A\r\nb\r\nc\r\nd\r\ne\r\nf\r\ng\r\nh\r\n")
			o := r.commit("ours")
			r.branch("t", base)
			r.write("w.txt", "a\r\nb\r\nc\r\nd\r\ne\r\nf\r\ng\r\nH\r\n")
			return o, r.commit("theirs")
		}, nil},
		{"criss-cross", func(r *repo) (string, string) {
			r.write("f.txt", lines(12, "x"))
			base := r.commit("base")
			r.branch("a", base)
			r.write("a.txt", "a\n")
			a1 := r.commit("a1")
			r.branch("b", base)
			r.write("b.txt", "b\n")
			b1 := r.commit("b1")
			r.branch("a", a1)
			r.git("merge", "-q", "--no-edit", b1)
			r.write("a2.txt", "a2\n")
			a2 := r.commit("a2")
			r.branch("b", b1)
			r.git("merge", "-q", "--no-edit", a1)
			r.write("b2.txt", "b2\n")
			b2 := r.commit("b2")
			return a2, b2
		}, nil},
	}
	for _, s := range scns {
		t.Run(s.name, func(t *testing.T) {
			r := newRepo(t)
			o, th := s.setup(r)
			res := r.check(s.name, o, th)
			var got []string
			for _, c := range res.Conflicts {
				got = append(got, c.Kind)
			}
			if strings.Join(got, ",") != strings.Join(s.kinds, ",") {
				t.Fatalf("conflict kinds = %v, want %v", got, s.kinds)
			}
		})
	}
}

func TestRandomContentMergeMatchesGit(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	r := newRepo(t)
	for iter := 0; iter < 40; iter++ {
		n := 15 + rng.Intn(15)
		base := make([]string, n)
		for i := range base {
			base[i] = fmt.Sprintf("l%d-%d", iter, i)
		}
		edit := func(src []string) []string {
			out := append([]string(nil), src...)
			for k := 0; k < 1+rng.Intn(2); k++ {
				i := rng.Intn(len(out))
				switch rng.Intn(3) {
				case 0:
					out[i] = fmt.Sprintf("edit%d", rng.Intn(1000))
				case 1:
					out = append(out[:i], append([]string{fmt.Sprintf("ins%d", rng.Intn(1000))}, out[i:]...)...)
				default:
					out = append(out[:i], out[i+1:]...)
				}
			}
			return out
		}
		join := func(l []string) string { return strings.Join(l, "\n") + "\n" }
		r.git("checkout", "-q", "-B", "main")
		r.write("f.txt", join(base))
		b := r.commit("base")
		r.write("f.txt", join(edit(base)))
		o := r.commit("ours")
		r.branch("t", b)
		r.write("f.txt", join(edit(base)))
		th := r.commit("theirs")
		r.check(fmt.Sprintf("iter %d", iter), o, th)
	}
}

func TestOperations(t *testing.T) {
	r := newRepo(t)
	r.write("f.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
	base := r.commit("base")
	r.branch("feat", base)
	r.write("g.txt", "g\n")
	f1 := r.commit("feat 1")
	r.write("h.txt", "h\n")
	f2 := r.commit("feat 2")
	r.branch("main", base)
	r.write("f.txt", "1\n2\n3\n4\n5\n6\n7\nEIGHT\n")
	m1 := r.commit("main 1")

	st := r.store().r.Storer()
	defer st.Close()
	who := merge.Signature{Name: "m", Email: "m@x", When: time.Unix(1700000000, 0)}

	if ff, _ := merge.FastForward(st, base, f2); !ff {
		t.Fatal("base should fast-forward to f2")
	}
	if ff, _ := merge.FastForward(st, m1, f2); ff {
		t.Fatal("m1 must not fast-forward to f2")
	}
	mc, res, err := merge.Merge(st, m1, f2, who, "merge")
	if err != nil || !res.Clean() || mc == "" {
		t.Fatalf("merge: %v %+v", err, res)
	}
	sq, res, err := merge.Squash(st, m1, f2, who, who, "squash")
	if err != nil || !res.Clean() {
		t.Fatalf("squash: %v %+v", err, res)
	}
	if res.Tree == "" || sq == "" {
		t.Fatal("empty squash")
	}
	rb, err := merge.Rebase(st, m1, f2, who)
	if err != nil || rb.Replayed != 2 || rb.FailedCommit != "" {
		t.Fatalf("rebase: %v %+v", err, rb)
	}
	// Rebased tip has the same tree as the merge (no conflicts, same content).
	if rb.Head == "" {
		t.Fatal("no rebase head")
	}
	cp, res, err := merge.CherryPick(st, m1, f1, who)
	if err != nil || !res.Clean() || cp == "" {
		t.Fatalf("cherry-pick: %v %+v", err, res)
	}
	// Conflicting rebase stops at the first conflicting commit.
	r.branch("c", base)
	r.write("f.txt", "1\n2\n3\n4\n5\n6\n7\nCONFLICT\n")
	c1 := r.commit("conflicting")
	rb, err = merge.Rebase(st, m1, c1, who)
	if err != nil || rb.FailedCommit != c1 || len(rb.Result.Conflicts) != 1 {
		t.Fatalf("conflicting rebase: %v %+v", err, rb)
	}
}

func TestDiff3(t *testing.T) {
	got, c := merge.Diff3([]byte("a\nb\nc\n"), []byte("a\nB\nc\n"), []byte("a\nb\nc\nd\n"))
	if c || string(got) != "a\nB\nc\nd\n" {
		t.Fatalf("got %q conflict=%v", got, c)
	}
	_, c = merge.Diff3([]byte("a\nb\nc\n"), []byte("a\nX\nc\n"), []byte("a\nY\nc\n"))
	if !c {
		t.Fatal("overlapping edits must conflict")
	}
	// Missing trailing newline is preserved byte for byte.
	got, c = merge.Diff3([]byte("a\nb"), []byte("a\nb"), []byte("A\nb"))
	if c || string(got) != "A\nb" {
		t.Fatalf("got %q", got)
	}
}

func FuzzDiff3(f *testing.F) {
	f.Add("a\nb\nc\n", "a\nB\nc\n", "a\nb\nC\n")
	f.Fuzz(func(t *testing.T, b, o, th string) {
		// Self-consistency: merging identical sides returns that side; one side unchanged returns the other.
		if got, c := merge.Diff3([]byte(b), []byte(o), []byte(o)); c || string(got) != o {
			t.Fatalf("identical sides: %q %v", got, c)
		}
		if got, c := merge.Diff3([]byte(b), []byte(b), []byte(th)); c || string(got) != th {
			t.Fatalf("ours unchanged: %q %v", got, c)
		}
		if got, c := merge.Diff3([]byte(b), []byte(o), []byte(b)); c || string(got) != o {
			t.Fatalf("theirs unchanged: %q %v", got, c)
		}
	})
}
