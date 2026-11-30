import { buildRows, defaultCollapsed, formatLineHash, parseLineHash, type LogEntry, type StepInfo } from "./logRows";

const e = (n: number, step: number, text = `l${n}`): LogEntry => ({ n, step, ts: "", stream: "stdout", text });
const steps: StepInfo[] = [
  { idx: 0, name: "build", status: "completed", conclusion: "success" },
  { idx: 1, name: "test", status: "completed", conclusion: "failure" },
  { idx: 2, name: "later", status: "pending", conclusion: "" },
];

describe("buildRows", () => {
  const lines = [e(1, -1), e(2, 0), e(3, 1), e(4, 1)];
  it("puts Set up job first and skips pending Steps without lines", () => {
    const rows = buildRows(lines, steps, new Set());
    expect(rows.filter((r) => r.kind === "head").map((r) => r.kind === "head" && r.name)).toEqual(["Set up job", "build", "test"]);
    expect(rows).toHaveLength(7);
  });
  it("omits lines of collapsed Steps but keeps their count", () => {
    const rows = buildRows(lines, steps, new Set([1]));
    const head = rows.find((r) => r.kind === "head" && r.step === 1);
    expect(head).toMatchObject({ count: 2, collapsed: true });
    expect(rows.some((r) => r.kind === "line" && r.entry.step === 1)).toBe(false);
  });
});

describe("defaultCollapsed", () => {
  it("collapses successes only when the Job is complete", () => {
    expect([...defaultCollapsed(steps, true)].sort()).toEqual([-1, 0].map(String).map(Number).sort());
    expect(defaultCollapsed(steps, false).size).toBe(0);
  });
});

describe("line hashes", () => {
  it("parses and formats single lines and ranges", () => {
    expect(parseLineHash("#L42")).toEqual([42, 42]);
    expect(parseLineHash("#L20-L10")).toEqual([10, 20]);
    expect(parseLineHash("#foo")).toBeNull();
    expect(formatLineHash([5, 5])).toBe("#L5");
    expect(formatLineHash([10, 20])).toBe("#L10-L20");
  });
});

it("puts the synthetic Service logs section (step -2) after the Steps and names it", () => {
  const rows = buildRows(
    [{ n: 1, step: -2, ts: "", stream: "stdout", text: "[db] FATAL" }, { n: 2, step: 0, ts: "", stream: "stdout", text: "go test" }, { n: 3, step: -1, ts: "", stream: "stdout", text: "pull" }],
    [{ idx: 0, name: "test", status: "completed", conclusion: "failure" }], new Set());
  const heads = rows.filter((r) => r.kind === "head").map((r) => (r.kind === "head" ? r.name : ""));
  expect(heads).toEqual(["Set up job", "test", "Service logs"]);
});
