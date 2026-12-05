import { describe, expect, it } from "vitest";
import { diffFromDefaults, fromToml, toToml, validatePolicy, type PolicyDoc } from "./policy";

const doc: PolicyDoc = {
  tier: "act",
  branches: { own_prefix: "agent/{agent}/", push_allow: ["agent/**", "fix/**"] },
  paths: { allow: ["src/**"], protected: ["Dockerfile", "**/*.lock"], deny: [] },
  merge: { allowed: true, strategies: ["squash"], max_changed_lines: 400 },
  quota: { pushes_per_hour: 30 },
  overrides: [{ agents: ["scout"], tier: "suggest" }],
};

describe("policy TOML", () => {
  it("round-trips a document", () => expect(fromToml(toToml(doc))).toEqual(doc));
  it("reads comments, multi-line arrays and reports the line of an error", () => {
    expect(fromToml('tier = "act" # who\n[paths]\nprotected = [\n  "a", # one\n  "b"\n]\n').paths?.protected).toEqual(["a", "b"]);
    expect(() => fromToml('tier = "act"\nnonsense')).toThrow(/line 2/);
    expect(() => fromToml("tier = act")).toThrow(/line 1/);
  });
  it("validates keys, tier and lists", () => {
    expect(validatePolicy(doc)).toBe("");
    expect(validatePolicy({ tier: "god" as never })).toMatch(/tier/);
    expect(validatePolicy({ nope: 1 } as never)).toMatch(/unknown key/);
    expect(validatePolicy({ paths: { allow: "src" as never } })).toMatch(/list/);
  });
  it("keeps only what differs from the defaults", () => {
    expect(diffFromDefaults({ tier: "act", quota: { open_prs: 5, pushes_per_hour: 9 } }, { tier: "suggest", quota: { open_prs: 5, pushes_per_hour: 30 } })).toEqual({ tier: "act", quota: { pushes_per_hour: 9 } });
    expect(diffFromDefaults({ tier: "act" }, { tier: "act" })).toBeUndefined();
  });
});
