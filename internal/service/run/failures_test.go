package run

import (
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const junitFail = `<testsuite><testcase classname="p" name="T"><failure message="bad S3CRET">at a_test.go:5</failure></testcase></testsuite>`

func TestFailuresGreenJobWithFailingReportStaysSuccess(t *testing.T) {
	e, be, _, _ := ciBackend(t)
	be.Masker = nil
	j := e.claim()
	if err := be.ReportFiles(e.ctx, j.ID, []proto.ReportFile{{Format: "junit", Path: "r.xml", StepIndex: -1, Data: []byte(junitFail)}}); err != nil {
		t.Fatal(err)
	}
	if err := be.Complete(e.ctx, j.ID, proto.Result{Conclusion: "success"}); err != nil {
		t.Fatal(err)
	}
	got, _ := e.s.Store.Q().JobByID(e.ctx, j.ID)
	if got.Conclusion != "success" {
		t.Fatalf("findings must not change the conclusion: %s", got.Conclusion)
	}
	rows, _ := e.s.Store.Q().FailuresOfJob(e.ctx, j.ID)
	if len(rows) != 1 || rows[0].Test != "p.T" || rows[0].Path != "a_test.go" || rows[0].FirstSeenRun == 0 {
		t.Fatalf("%+v", rows)
	}
	arts, _ := e.s.Store.Q().ArtifactsOfRun(e.ctx, j.RunID)
	if len(arts) != 1 || arts[0].Kind != "failure_bundle" || arts[0].Name != "failures.json" {
		t.Fatalf("%+v", arts)
	}
}

func TestFailuresMaskedMissingAndHeuristic(t *testing.T) {
	e, be, _, _ := ciBackend(t)
	be.Masker = nil
	j := e.claim()
	if err := be.ReportFiles(e.ctx, j.ID, []proto.ReportFile{{Format: "junit", Path: "none.xml", Missing: true}}); err != nil {
		t.Fatal(err)
	}
	e.finish2(t, be, j, "success")
	rows, _ := e.s.Store.Q().FailuresOfJob(e.ctx, j.ID)
	if len(rows) != 1 || rows[0].Rule != "report.missing" || rows[0].Severity != "warning" {
		t.Fatalf("%+v", rows)
	}
}

func (e *env) finish2(t *testing.T, be *Backend, j *store.Job, concl string) {
	t.Helper()
	if err := be.Complete(e.ctx, j.ID, proto.Result{Conclusion: concl}); err != nil {
		t.Fatal(err)
	}
}

func TestFailedJobWithoutReportsGetsStepFinding(t *testing.T) {
	e, be, _, _ := ciBackend(t)
	j := e.claim()
	steps, _ := e.s.Store.Q().StepsOfJob(e.ctx, j.ID)
	steps[0].Conclusion, steps[0].Status, steps[0].ExitCode = store.ConclFailure, store.StepCompleted, 2
	if err := e.s.Store.Q().UpdateStep(e.ctx, steps[0]); err != nil {
		t.Fatal(err)
	}
	e.finish2(t, be, j, "failure")
	rows, _ := e.s.Store.Q().FailuresOfJob(e.ctx, j.ID)
	if len(rows) != 1 || rows[0].Tool != "step" || !strings.Contains(rows[0].Message, "exited with code 2") {
		t.Fatalf("%+v", rows)
	}
	// a cancelled Job produces none
	e2, be2, _, _ := ciBackend(t)
	j2 := e2.claim()
	e2.finish2(t, be2, j2, "cancelled")
	if rows, _ := e2.s.Store.Q().FailuresOfJob(e2.ctx, j2.ID); len(rows) != 0 {
		t.Fatal("cancelled must have none")
	}
}
