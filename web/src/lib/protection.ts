/** Protection rule fields (SPEC §10.1) as returned by `GET /repos/{owner}/{name}/protection`. */
export interface ProtectionRules {
  block_force_push: boolean; block_deletion: boolean; require_pr: boolean; required_approvals: number;
  require_human_approval: boolean; dismiss_stale_approvals: boolean; require_codeowner_review: boolean;
  required_checks: string[] | null; require_signed_commits: boolean; require_linear_history: boolean; bypass: string[] | null;
}
export interface ProtectionRule { id: string; kind: "branch" | "tag"; pattern: string; rules: ProtectionRules }

export const EMPTY_RULES: ProtectionRules = {
  block_force_push: false, block_deletion: false, require_pr: false, required_approvals: 0, require_human_approval: false,
  dismiss_stale_approvals: false, require_codeowner_review: false, required_checks: [], require_signed_commits: false,
  require_linear_history: false, bypass: [],
};

/** Human-readable summary of what a rule enforces, in the order of the settings form. */
export function summarize(r: ProtectionRules): string {
  const out: string[] = [];
  if (r.require_pr) out.push("require Pull Request");
  if (r.required_approvals > 0) out.push(`${r.required_approvals} approval${r.required_approvals === 1 ? "" : "s"}`);
  if (r.require_human_approval) out.push("human approval");
  if (r.dismiss_stale_approvals) out.push("dismiss stale approvals");
  if (r.require_codeowner_review) out.push("code owner review");
  if (r.require_signed_commits) out.push("signed commits");
  if (r.require_linear_history) out.push("linear history");
  if (r.block_force_push) out.push("no force push");
  if (r.block_deletion) out.push("no deletion");
  for (const c of r.required_checks ?? []) out.push(`required check ${c}`);
  return out.join(", ") || "no restrictions";
}

/**
 * Plain-language list of what a rule would block, for the "What this rule blocks" preview in the rule editor.
 * `kind` is "branch" or "tag" (tags have no merges, so merge requirements are left out). An empty list means the rule restricts nothing.
 */
export function blocks(r: ProtectionRules, kind: "branch" | "tag"): string[] {
  const out: string[] = [];
  if (r.require_pr && kind === "branch") out.push("Direct pushes: changes must arrive through a Pull Request");
  if (r.block_force_push) out.push("Force pushes that rewrite history");
  if (r.block_deletion) out.push("Deleting the ref");
  if (r.require_signed_commits) out.push("Pushing commits without a verified signature");
  if (kind === "branch") {
    if (r.required_approvals > 0) out.push(`Merging with fewer than ${r.required_approvals} approval${r.required_approvals === 1 ? "" : "s"}`);
    if (r.require_human_approval) out.push("Merging without an approval from a User");
    if (r.require_codeowner_review) out.push("Merging without a code owner approval");
    if (r.require_linear_history) out.push("Merge commits (history must stay linear)");
    for (const c of r.required_checks ?? []) out.push(`Merging before check ${c} passes`);
  }
  return out;
}
