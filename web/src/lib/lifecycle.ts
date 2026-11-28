import { api } from "./api";
import type { RepoResponse } from "./repos";

/** Typed calls for the Repository lifecycle API: fork, archive, template, transfer requests and web editing. */

const enc = (owner: string, repo: string) => `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`;

/** A pending request to move a Repository to another owner (GET /user/transfers, POST …/transfer). */
export interface Transfer { id: string; repo: string; from_owner: string; to: string; to_kind: string; new_name?: string; status: string; expires_at: string }

export const forkRepo = (owner: string, repo: string, body: { owner?: string; name?: string; default_branch_only?: boolean }) =>
  api<RepoResponse>("POST", `${enc(owner, repo)}/fork`, body);
export const setArchived = (owner: string, repo: string, archived: boolean) => api<RepoResponse>("PUT", `${enc(owner, repo)}/archived`, { archived });
export const setTemplate = (owner: string, repo: string, template: boolean) => api<RepoResponse>("PUT", `${enc(owner, repo)}/template`, { template });
export const requestTransfer = (owner: string, repo: string, body: { owner: string; name?: string; force?: boolean }) =>
  api<{ transfer?: Transfer; repo?: RepoResponse["repo"] }>("POST", `${enc(owner, repo)}/transfer`, body);
export const pendingTransfer = (owner: string, repo: string) => api<{ transfer: Transfer }>("GET", `${enc(owner, repo)}/transfer`);
export const answerTransfer = (owner: string, repo: string, action: "accept" | "reject") => api("POST", `${enc(owner, repo)}/transfer/${action}`);
export const cancelTransfer = (owner: string, repo: string) => api("DELETE", `${enc(owner, repo)}/transfer`);

/** The loaded editable file with the protection preview for its branch (GET …/contents/{path}?ref=). */
export interface FileDoc {
  ref: string; path: string; editable: boolean; reason?: string; sha?: string; size?: number; content?: string;
  preview?: { branch: string; direct_allowed: boolean; rule?: string; reason?: string; can_write: boolean; archived: boolean };
}
export interface CommitResult { commit: string; branch: string; new_branch: boolean }

const pathEnc = (p: string) => p.split("/").map(encodeURIComponent).join("/");
export const loadFile = (owner: string, repo: string, ref: string, path: string) =>
  api<FileDoc>("GET", `${enc(owner, repo)}/contents/${pathEnc(path)}?ref=${encodeURIComponent(ref)}`);

/** Fields the commit dialog collects. */
export interface CommitForm { message: string; branch: string; new_branch?: string; signoff: boolean }

/** base64 of UTF-8 text. */
export const b64 = (s: string) => btoa(String.fromCharCode(...new TextEncoder().encode(s)));

export const putFile = (owner: string, repo: string, path: string, f: CommitForm & { content: string; sha?: string; from_path?: string }) =>
  api<CommitResult>("PUT", `${enc(owner, repo)}/contents/${pathEnc(path)}`, { ...f, content: b64(f.content) });
export const deleteFile = (owner: string, repo: string, path: string, f: CommitForm & { sha?: string }) =>
  api<CommitResult>("DELETE", `${enc(owner, repo)}/contents/${pathEnc(path)}`, f);

/** Uploads files as one commit (multipart). Existing paths conflict (409) unless `overwrite`. */
export async function uploadFiles(owner: string, repo: string, files: { path: string; file: File }[], f: CommitForm & { overwrite?: boolean }): Promise<CommitResult> {
  const fd = new FormData();
  fd.set("message", f.message); fd.set("branch", f.branch); fd.set("signoff", String(f.signoff));
  if (f.new_branch) fd.set("new_branch", f.new_branch);
  if (f.overwrite) fd.set("overwrite", "true");
  for (const x of files) { fd.append("paths", x.path); fd.append("files", x.file, x.file.name); }
  return api<CommitResult>("POST", `${enc(owner, repo)}/contents`, fd);
}

/** Owners named in a CODEOWNERS text that are not a user or Team (POST …/codeowners/check). */
export const checkCodeowners = (owner: string, repo: string, content: string) =>
  api<{ unknown: string[] }>("POST", `${enc(owner, repo)}/codeowners/check`, { content });
