import { POL } from "../mock/data";

/** Glob match used by the mock explainer (`**` spans directories, `*` does not). */
export function globMatch(g: string, p: string) {
  const re = "^" + g.replace(/[.+^$()|[\]\\]/g, "\\$&").replace(/\*\*\//g, "(?:.*/)?").replace(/\*\*/g, ".*").replace(/(?<!\.)\*/g, "[^/]*") + "$";
  return new RegExp(re).test(p);
}

export interface Verdict { path: string; d: "allow" | "deny" | "pr"; rule: string; why: string }

/** Mock Autonomy Policy evaluation, ported from the mockup's explain(): deny > branch > protected > tier > protection > allow > default closed. */
export function explain(agent: string, branch: string, pathList: string) {
  const tier = agent === "scout" ? "act" : "suggest";
  const rows: Verdict[] = pathList.split(",").map((s) => s.trim()).filter(Boolean).map((p) => {
    if (POL.deny.some((g) => globMatch(g, p))) return { path: p, d: "deny", rule: "policy.path.deny", why: "matches a denied path: never writable by Agents" };
    if (tier === "suggest" && !branch.startsWith(`agent/${agent}/`)) return { path: p, d: "deny", rule: "policy.branch", why: `suggest tier may push only to agent/${agent}/**` };
    if (POL.protected.some((g) => globMatch(g, p))) return { path: p, d: "pr", rule: "policy.path.protected", why: "allowed only through a Pull Request approved by a User" };
    if (tier === "suggest") return { path: p, d: "allow", rule: "policy.tier", why: "own branch, opens draft Pull Requests only" };
    if (branch === "main") return { path: p, d: "deny", rule: "protection.require_pr", why: "main is protected: changes land through Pull Requests" };
    if (POL.allow.some((g) => globMatch(g, p))) return { path: p, d: "allow", rule: "policy.path.allow", why: "direct push allowed (within Plan scope)" };
    return { path: p, d: "pr", rule: "policy.path.default_closed", why: "matches no list; act tier treats it as protected" };
  });
  return { tier, rows };
}
