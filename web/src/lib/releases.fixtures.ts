import type { ReleaseJson } from "./releases";

export const asset = { id: "a1", name: "app.tgz", size: 2048, sha256: "f".repeat(64), content_type: "application/gzip", downloads: 3, generated: false, url: "/bob/atlas-api/releases/download/v1.0.0/app.tgz" };
export const release: ReleaseJson = {
  id: "r1", tag: "v1.0.0", target_sha: "a".repeat(40), target_ref: "main", title: "One", notes: "Hello", draft: false, prerelease: false, latest: true, latest_mode: "auto",
  tag_missing: false, tag_moved: false, created_at: "2026-01-01T00:00:00Z", published_at: "2026-01-01T00:00:00Z", author: { slug: "bob", kind: "user" }, created_via: "ui",
  assets: [asset], source_archives: { zip: "/bob/atlas-api/archive/v1.0.0.zip", tar_gz: "/bob/atlas-api/archive/v1.0.0.tar.gz" }, url: "", html_url: "",
};
