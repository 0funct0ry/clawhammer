import { api } from "./api";
import { repoApi } from "./browse";

/** One validation finding (SPEC §13.7 plus severity and file). */
export interface Diag { file?: string; severity: "error" | "warning" | "info"; code: string; pointer: string; line: number; col: number; message: string; hint?: string }

export interface PipelineSummary {
  stem: string; name: string; path: string; format: "yaml" | "toml"; sha: string; triggers: string[]; job_count: number; valid: boolean;
  last_error?: string; errors: Diag[]; warnings: Diag[];
}
export interface GraphNode { key: string; name: string; image?: string; needs: string[]; when?: string; matrix_size: number; steps: number; services?: string[]; env_keys?: string[]; depth: number }
export interface Graph { nodes: GraphNode[]; edges: { from: string; to: string }[] }
/** Loose view of the model: only what the Triggers tab shows. */
export interface PipelineModel {
  on?: {
    push?: { branches?: string[]; tags?: string[]; paths?: string[]; paths_ignore?: string[] };
    pull_request?: { branches?: string[]; paths?: string[]; types?: string[] };
    schedule?: { cron: string; timezone?: string; branch?: string }[];
    manual?: { inputs?: Record<string, { type: string; default?: unknown; options?: string[]; required?: boolean; description?: string }> };
    webhook?: { secret?: string };
    agent?: { allowed?: boolean };
  };
}
export interface PipelineDetail extends PipelineSummary { blob_sha: string; source: string; model?: PipelineModel; graph?: Graph }

export interface JobPlan {
  id: string; key: string; name: string; check: string; image: string; needs?: string[]; state: "queued" | "blocked" | "skipped"; reason?: string;
  when?: string; conditional?: boolean; deferred?: string[]; timeout: string; env_keys?: string[]; steps: number; services?: string[];
}
export interface Plan { pipeline: string; stem: string; event: string; matched: boolean; reason?: string; concurrency_group?: string; jobs: JobPlan[]; inputs?: Record<string, unknown> }
export interface PlanRequest { event: string; ref: string; inputs: Record<string, string>; changed_paths: string[] }

export const pipelinesApi = (owner: string, repo: string) => `${repoApi(owner, repo)}/pipelines`;
export const pipelineUrl = (owner: string, repo: string, stem: string) => `/${owner}/${repo}/runs/pipelines/${encodeURIComponent(stem)}`;

/** Simulate an event against a Pipeline definition (defRef = branch to read the file from). */
export function planPipeline(owner: string, repo: string, stem: string, req: PlanRequest, defRef?: string) {
  return api<Plan>("POST", `${pipelinesApi(owner, repo)}/${encodeURIComponent(stem)}/plan${defRef ? `?ref=${encodeURIComponent(defRef)}` : ""}`, req);
}

export interface ValidateResult { path: string; ok: boolean; errors: Diag[]; warnings: Diag[] }
/** Validate file contents without saving them. */
export function validateFiles(files: { path: string; content: string }[]) {
  return api<{ files: ValidateResult[] }>("POST", "/pipelines/validate", { files });
}

/** True for paths the editor validates as Pipeline files. */
export const isPipelinePath = (p: string) => /^\.clawhammer\/(pipeline|pipelines\/[^/]+)\.(ya?ml|toml)$/.test(p.trim());
export const stemOf = (p: string) => (p.split("/").pop() ?? "").replace(/\.[^.]+$/, "");

/** Commit-status roll-up as the StatusIcon variant. */
export function statusIcon(state?: string): "ok" | "err" | "q" | null {
  return state === "success" ? "ok" : state === "failure" || state === "error" ? "err" : state === "pending" ? "q" : null;
}
