package issue

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestBulkMixedPermissions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "i.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q, now := st.Q(), time.Now()
	mk := func(name string) *store.UserRow {
		id := domain.NewID()
		if err := q.CreateUser(ctx, id, name, name, name+"@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		u, _ := q.UserByID(ctx, id)
		return u
	}
	owner, vera := mk("owner"), mk("vera")
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: domain.OwnerUser, OwnerID: owner.ID, Owner: "owner", Name: "demo", Visibility: domain.VisPublic, DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	_ = q.CreateLabel(ctx, r.ID, &domain.Label{ID: domain.NewID(), Name: "bug", Color: "ff0000"})
	svc := New(st, nil)
	mkIssue := func(by *store.UserRow, title string) int {
		i, err := svc.Create(ctx, by, r, CreateInput{Title: title})
		if err != nil {
			t.Fatal(err)
		}
		return i.Number
	}
	theirs, mine := mkIssue(owner, "owners"), mkIssue(vera, "veras")

	closed := domain.IssueClosed
	res, err := svc.Bulk(ctx, vera, r, []int{theirs, mine, 999}, BulkPatch{State: &closed})
	if err != nil {
		t.Fatal(err)
	}
	if res[0].OK || res[0].Rule != "issue.edit_denied" || !res[1].OK || res[2].OK {
		t.Fatalf("%+v", res)
	}
	if i, _ := q.IssueByNumber(ctx, r.ID, theirs); i.State != domain.IssueOpen {
		t.Fatal("denied item must stay open")
	}

	// labels add/remove merge into the existing set for the owner
	res, _ = svc.Bulk(ctx, owner, r, []int{theirs, mine}, BulkPatch{AddLabels: []string{"bug"}})
	if !res[0].OK || !res[1].OK {
		t.Fatalf("%+v", res)
	}
	res, _ = svc.Bulk(ctx, owner, r, []int{theirs}, BulkPatch{RemoveLabels: []string{"bug"}})
	if i, _ := q.IssueByNumber(ctx, r.ID, theirs); !res[0].OK || len(i.Labels) != 0 {
		t.Fatalf("%+v", i.Labels)
	}
	if _, err := svc.Bulk(ctx, owner, r, nil, BulkPatch{}); err == nil {
		t.Fatal("empty selection must be rejected")
	}

	// lock / pin / delete need the right level
	if _, err := svc.SetLocked(ctx, vera, r, theirs, true, ""); err == nil {
		t.Fatal("reader locked")
	}
	if i, err := svc.SetLocked(ctx, owner, r, theirs, true, "resolved"); err != nil || !i.Locked || i.LockReason != "resolved" {
		t.Fatal(i, err)
	}
	if _, err := svc.SetLocked(ctx, owner, r, theirs, true, "bogus"); err == nil {
		t.Fatal("bad reason accepted")
	}
	if i, err := svc.SetLocked(ctx, owner, r, theirs, false, ""); err != nil || i.Locked {
		t.Fatal(i, err)
	}
	if _, err := svc.SetPinned(ctx, owner, r, theirs, true); err != nil {
		t.Fatal(err)
	}
	var nums []int
	for _, t2 := range []string{"a", "b", "c"} {
		nums = append(nums, mkIssue(owner, t2))
	}
	for k, n := range nums {
		_, err := svc.SetPinned(ctx, owner, r, n, true)
		if (k < 2) != (err == nil) {
			t.Fatalf("pin %d: %v", k, err)
		}
	}
	if err := svc.Delete(ctx, vera, r, mine); err == nil {
		t.Fatal("reader deleted")
	}
	if err := svc.Delete(ctx, owner, r, mine); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, owner, r, mine); err == nil {
		t.Fatal("deleted issue still readable")
	}

	// subscriptions
	sub, err := svc.Subscribe(ctx, vera, r, theirs, true)
	if err != nil || !sub.Subscribed {
		t.Fatal(sub, err)
	}
	if sub, _ = svc.Subscribe(ctx, vera, r, theirs, false); sub.Subscribed {
		t.Fatal("still subscribed")
	}
}
