import { repoApi } from "./browse";

/** One downloadable file of a Release (GET /repos/{o}/{r}/releases). */
export interface ReleaseAssetJson { id: string; name: string; size: number; sha256: string; content_type: string; downloads: number; generated: boolean; url: string }
/** A Release as the REST API returns it. */
export interface ReleaseJson {
  id: string; tag: string; target_sha: string; target_ref: string; title: string; notes: string;
  draft: boolean; prerelease: boolean; latest: boolean; latest_mode: "auto" | "pin" | "never";
  tag_missing: boolean; tag_moved: boolean; created_at: string; published_at: string | null;
  author: { slug: string; kind: string }; created_via: string; source_run?: string; assets: ReleaseAssetJson[];
  source_archives: { zip: string; tar_gz: string }; url: string; html_url: string;
}
/** Run → Release outcome (GET /runs/{n}/release). */
export interface RunReleaseJson { run_id: string; status: "ok" | "failed" | "skipped"; message: string; assets_attached: number; finished_at: string; release?: { tag: string; draft: boolean; html_url: string } }

/** `/api/v1` path of a Repository's Releases. */
export const releasesApi = (owner: string, repo: string) => `${repoApi(owner, repo)}/releases`;
/** Path segment for a tag in the API (slashes are escaped) and in the web routes (slashes are kept). */
export const tagApi = (tag: string) => encodeURIComponent(tag);
export const tagWeb = (tag: string) => tag.split("/").map(encodeURIComponent).join("/");

/** The state word of a Release: draft, pre-release, latest or published. */
export function releaseState(r: Pick<ReleaseJson, "draft" | "prerelease" | "latest">): "draft" | "pre-release" | "latest" | "published" {
  return r.draft ? "draft" : r.prerelease ? "pre-release" : r.latest ? "latest" : "published";
}

/** Asset names must be a plain, non-hidden basename. Returns an error text or "". */
export function assetNameError(name: string): string {
  if (!name.trim()) return "Name is required.";
  if (name.length > 255) return "Name is too long.";
  if (/[\\/]/.test(name) || name === "." || name === "..") return "Name cannot contain a slash.";
  return "";
}
