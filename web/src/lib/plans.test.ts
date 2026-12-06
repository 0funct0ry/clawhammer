import { expect, it } from "vitest";
import { plan1, plan2 } from "../components/planFixtures";
import { diffPlans, statusLabel } from "./plans";

it("diffs revisions by file and text fields", () => {
  const d = diffPlans(plan1.doc, plan2.doc);
  expect(d).toMatchObject({ added: [], removed: ["extra.go"], changed: ["a.go"], summaryChanged: true, approachChanged: false, linesDelta: -28 });
});

it("labels statuses, with policy approvals called out", () => {
  expect(statusLabel({ status: "approved", auto_approved: true })).toBe("Approved by policy");
  expect(statusLabel({ status: "approved", decided_by: "daniel" })).toBe("Approved by @daniel");
  expect(statusLabel({ status: "changes_requested" })).toBe("Changes requested");
});
