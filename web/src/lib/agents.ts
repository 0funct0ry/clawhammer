/** An Agent Principal as returned by the Agent REST routes (SPEC §14.1). */
export interface Agent {
  id: string;
  slug: string;
  display_name: string;
  owner_kind: "user" | "org";
  owner: string;
  sponsor: string;
  provider: string;
  model: string;
  client: string;
  capabilities: string[];
  description: string;
  paused: boolean;
  paused_at?: string;
  pause_reason?: string;
  created_at: string;
}

/** The capabilities an Agent can be declared with (SPEC §14.2); `merge` is off by default. */
export const CAPABILITIES = ["read", "issues.comment", "issues.write", "plans.propose", "prs.open", "prs.review", "push", "runs.trigger", "merge", "leases", "trajectories.upload"];
export const DEFAULT_CAPABILITIES = CAPABILITIES.filter((c) => c !== "merge");
export const CLIENTS = ["claude-code", "codex", "cursor", "custom"];

/** `/{owner}/-/agents/{slug}`: the profile page of an Agent. */
export const agentPath = (a: Pick<Agent, "owner" | "slug">) => `/${a.owner}/-/agents/${a.slug}`;
