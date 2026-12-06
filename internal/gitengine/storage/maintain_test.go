package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
)

func newMaintRepo(t *testing.T, commits int) *Repo {
	t.Helper()
	path := filepath.Join(t.TempDir(), "r.git")
	if err := Init(path, "main"); err != nil {
		t.Fatal(err)
	}
	var l Locker
	r := l.Open(path)
	for i := 0; i < commits; i++ {
		if _, err := r.Seed(fmt.Sprintf("b%d", i), map[string]string{"f": fmt.Sprint(i)}, "a", "a@x", "m", time.Unix(1e9+int64(i), 0)); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func TestMaintainConsolidatesAndKeepsRefsReadable(t *testing.T) {
	r := newMaintRepo(t, 5)
	// an unreachable loose object, older than the grace period
	st := r.Storer()
	o := st.NewEncodedObject()
	o.SetType(plumbing.BlobObject)
	w, _ := o.Writer()
	_, _ = w.Write([]byte("garbage"))
	_ = w.Close()
	junk, _ := st.SetEncodedObject(o)
	st.Close()
	old := time.Now().Add(-48 * time.Hour)
	_ = filepath.WalkDir(filepath.Join(r.Path, "objects"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			_ = os.Chtimes(p, old, old)
		}
		return nil
	})
	res, err := r.Maintain(MaintainOptions{PruneGrace: time.Hour, MaxLoose: 3, MaxPacks: 4})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Repacked || res.PacksAfter != 1 || res.LooseAfter != 0 {
		t.Fatalf("not consolidated: %+v", res)
	}
	st = r.Storer()
	defer st.Close()
	if st.HasEncodedObject(junk) == nil {
		t.Fatal("unreachable object survived prune")
	}
	if _, err := os.Stat(filepath.Join(r.Path, "packed-refs")); err != nil {
		t.Fatalf("refs not packed: %v", err)
	}
	rep, err := r.Fsck()
	if err != nil || !rep.OK() || rep.Refs != 5 {
		t.Fatalf("fsck after maintain: %+v %v", rep, err)
	}
}

func TestMaintainRespectsGrace(t *testing.T) {
	r := newMaintRepo(t, 2)
	st := r.Storer()
	o := st.NewEncodedObject()
	o.SetType(plumbing.BlobObject)
	w, _ := o.Writer()
	_, _ = w.Write([]byte("fresh"))
	_ = w.Close()
	h, _ := st.SetEncodedObject(o)
	st.Close()
	if _, err := r.Maintain(MaintainOptions{PruneGrace: time.Hour, MaxLoose: 1}); err != nil {
		t.Fatal(err)
	}
	st = r.Storer()
	defer st.Close()
	if st.HasEncodedObject(h) != nil {
		t.Fatal("object younger than the grace period was pruned")
	}
}

func TestFsckDetectsCorruptionAndMissing(t *testing.T) {
	r := newMaintRepo(t, 1)
	if rep, _ := r.Fsck(); !rep.OK() {
		t.Fatalf("clean repo reported: %v", rep.Problems)
	}
	// delete the commit's loose object: the ref now dangles
	st := r.Storer()
	ref, _ := st.Reference(plumbing.NewBranchReferenceName("b0"))
	st.Close()
	h := ref.Hash().String()
	if err := os.Remove(filepath.Join(r.Path, "objects", h[:2], h[2:])); err != nil {
		t.Fatal(err)
	}
	rep, err := r.Fsck()
	if err != nil || rep.OK() {
		t.Fatalf("missing object not detected: %+v %v", rep, err)
	}
}
