import { expect, it } from "vitest";
import { formatDuration, stepDurations, stepFailed, summaryText } from "./trajectories";

it("formats durations and the summary line", () => {
  expect(formatDuration(180)).toBe("180 ms");
  expect(formatDuration(2310)).toBe("2.3 s");
  expect(formatDuration(252000)).toBe("4 m 12 s");
  expect(summaryText({ steps: 34, commands: 6, test_iterations: 2, duration_ms: 252000 })).toBe("34 steps, 6 commands, 2 test iterations, 4 m 12 s");
});

it("derives step durations and failures", () => {
  expect(stepDurations([{ t: 0, kind: "note", title: "a" }, { t: 500, kind: "note", title: "b" }])).toEqual([500, undefined]);
  expect(stepFailed({ t: 0, kind: "command", title: "x", data: { exit: 1 } })).toBe(true);
  expect(stepFailed({ t: 0, kind: "command", title: "x", data: { exit: 0 } })).toBe(false);
  expect(stepFailed({ t: 0, kind: "test", title: "x", data: { failed: ["T"] } })).toBe(true);
});
