package run

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestPayloadRendersReferencedSecretsAndVars(t *testing.T) {
	e := newEnv(t)
	box, _ := secret.NewBox(make([]byte, 32))
	masker := secret.NewMasker()
	be := &Backend{Service: e.s, Box: box, Masker: masker, ServerURL: "http://x", CloneBase: "http://x"}
	q := e.s.Store.Q()
	put := func(kind, id, name, val string) {
		ct, n, v, _ := box.Seal(kind, id, name, val)
		if err := q.PutSecret(e.ctx, &store.SecretRow{ScopeKind: kind, ScopeID: id, Name: name, Ciphertext: ct, Nonce: n, KeyVersion: v}, e.now); err != nil {
			t.Fatal(err)
		}
	}
	put(store.ScopeOwner, e.repo.OwnerID, "TOKEN", "owner-token-value")
	put(store.ScopeRepo, e.repo.ID, "TOKEN", "repo-token-value") // repo wins
	put(store.ScopeRepo, e.repo.ID, "UNUSED", "never-decrypted-value")
	_ = q.PutVariable(e.ctx, &store.VariableRow{ScopeKind: store.ScopeOwner, ScopeID: e.repo.OwnerID, Name: "REGION", Value: "eu"}, e.now)

	run := e.create("", false, jp("a"))
	jobs, _ := q.JobsOfRun(e.ctx, run.ID)
	j := jobs[0]
	sp := ExecSpec{Steps: []StepSpec{{Run: "deploy ${ secrets.TOKEN } ${ secrets.MISSING } ${ vars.REGION }"}}}
	b, _ := json.Marshal(sp)
	j.Spec = string(b)

	p, err := be.payload(e.ctx, j, run, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Steps[0].Run; got != "deploy repo-token-value  eu" {
		t.Fatalf("rendered %q", got)
	}
	if _, ok := p.Secrets["UNUSED"]; ok || len(p.Secrets) != 1 {
		t.Fatalf("only referenced secrets are decrypted: %v", p.Secrets)
	}
	if !strings.Contains(strings.Join(p.Notices, "|"), "secret MISSING is not defined") {
		t.Fatalf("notices %v", p.Notices)
	}
	if out := masker.Mask(j.ID, "x repo-token-value y"); strings.Contains(out, "repo-token-value") {
		t.Fatalf("masker not registered: %q", out)
	}

	// An unapproved fork-PR Run gets no Secrets.
	run.Approval = store.ApprovalRequired
	p, _ = be.payload(e.ctx, j, run, false)
	if strings.Contains(p.Steps[0].Run, "repo-token-value") || len(p.Secrets) != 0 {
		t.Fatalf("secrets leaked to unapproved run: %q", p.Steps[0].Run)
	}
	if !strings.Contains(strings.Join(p.Notices, "|"), "withheld") {
		t.Fatalf("notices %v", p.Notices)
	}
}

func testBox(t *testing.T) *secret.Box {
	t.Helper()
	b, err := secret.NewBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func putSecret(t *testing.T, e *env, be *Backend, name, val string) {
	t.Helper()
	ct, n, v, _ := be.Box.Seal(store.ScopeRepo, e.repo.ID, name, val)
	if err := e.s.Store.Q().PutSecret(e.ctx, &store.SecretRow{ScopeKind: store.ScopeRepo, ScopeID: e.repo.ID, Name: name, Ciphertext: ct, Nonce: n, KeyVersion: v}, e.now); err != nil {
		t.Fatal(err)
	}
}

func TestMirrorTriggeredRunGetsNoSecrets(t *testing.T) {
	e := newEnv(t)
	be := &Backend{Service: e.s, Box: testBox(t), Masker: secret.NewMasker(), ServerURL: "http://x", CloneBase: "http://x"}
	putSecret(t, e, be, "TOKEN", "repo-token-value")
	if err := e.s.Store.Q().SetRepoIsMirror(e.ctx, e.repo.ID, true); err != nil {
		t.Fatal(err)
	}
	run := e.create("", false, jp("a"))
	run.Trigger, run.TriggerActorID = "push", ""
	jobs, _ := e.s.Store.Q().JobsOfRun(e.ctx, run.ID)
	j := jobs[0]
	b, _ := json.Marshal(ExecSpec{Steps: []StepSpec{{Run: "deploy ${ secrets.TOKEN }"}}})
	j.Spec = string(b)
	p, err := be.payload(e.ctx, j, run, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(p.Steps[0].Run, "repo-token-value") || len(p.Secrets) != 0 {
		t.Fatalf("secrets leaked to a Mirror-triggered Run: %q", p.Steps[0].Run)
	}
	if !strings.Contains(strings.Join(p.Notices, "|"), "Mirror") {
		t.Fatalf("notices %v", p.Notices)
	}
}
