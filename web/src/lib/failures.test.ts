import { failureRanges, fileLink, flatten, groupByFile, isNew, logHash, type FailureEntry, type RunBundle } from "./failures";

const e = (o: Partial<FailureEntry>): FailureEntry => ({ tool: "t", severity: "error", kind: "lint", message: "m", fingerprint: "f", ...o });

it("builds log hashes and sorted unique ranges", () => {
  expect(logHash({ log_ref: { job_id: "j", lines: [4, 9] } })).toBe("#L4-L9");
  expect(logHash({ log_ref: { job_id: "j", lines: [4, 4] } })).toBe("#L4");
  expect(logHash({})).toBe("");
  const r = (a: number, b: number) => ({ log_ref: { job_id: "j", lines: [a, b] } });
  expect(failureRanges([r(10, 12), r(3, 4), r(10, 12), {}])).toEqual([[3, 4], [10, 12]]);
});
it("groups by file: most errors first, path-less last", () => {
  const b: RunBundle = { schema: "s", run: { id: "r", number: 1, sha: "x", ref: "" }, summary: { failed: 0, errors: 0, warnings: 0, notes: 0, truncated: 0 },
    jobs: [{ key: "a", job_id: "j", conclusion: "failure", exit_code: 1, summary: { failed: 0, errors: 0, warnings: 0, notes: 0, truncated: 0 },
      failures: [e({ path: "z.go" }), e({ path: "b.go", severity: "warning" }), e({ path: "y.go" }), e({ path: "y.go" }), e({})] }] };
  expect(groupByFile(flatten(b)).map((g) => g.path)).toEqual(["y.go", "z.go", "b.go", ""]);
});
it("knows new findings and file links", () => {
  expect(isNew({ first_seen_run: 5 }, 5)).toBe(true);
  expect(isNew({ first_seen_run: 2 }, 5)).toBe(false);
  expect(fileLink("o", "r", "abc", { path: "a/b.go", line: 3 })).toBe("/o/r/blob/abc/a/b.go#L3");
  expect(fileLink("o", "r", "abc", {})).toBe("");
});

import { placeAnnotations, prFailures, type PrFailure, type PullFailuresDoc } from "./failures";

const pf = (line: number | undefined, extra: Partial<PrFailure> = {}): PrFailure => ({ ...e({ line }), runNumber: 7, pipeline: "ci", jobId: "j", jobKey: "test", ...extra });

it("places findings on shown lines and collects the rest", () => {
  const r = placeAnnotations([pf(3), pf(3), pf(99), pf(undefined)], new Set([3, 4]));
  expect(r.byLine.get(3)).toHaveLength(2);
  expect(r.outside).toHaveLength(2);
  expect(r.hidden).toBe(0);
});
it("caps inline annotations at 50 per file and counts the overflow", () => {
  const many = Array.from({ length: 60 }, () => pf(1));
  const r = placeAnnotations(many, new Set([1]));
  expect(r.byLine.get(1)).toHaveLength(50);
  expect(r.hidden).toBe(10);
});
it("flattens the PR response with each finding's Job", () => {
  const d: PullFailuresDoc = { sha: "abc", runs: [{ pipeline: "ci", number: 7, sha: "abc", status: "completed", jobs: { j1: "test" }, failures: [e({ log_ref: { job_id: "j1" } })] }] };
  expect(prFailures(d)[0]).toMatchObject({ runNumber: 7, jobKey: "test", jobId: "j1" });
});
