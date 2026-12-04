import { csrfToken } from "./api";
import { releasesApi, tagApi, type ReleaseAssetJson } from "./releases";

export interface UploadHandle { done: Promise<ReleaseAssetJson>; cancel: () => void }

/** Streams one file as the raw request body with progress; one file per request (the server stores it under `name`). */
export function uploadAsset(owner: string, repo: string, tag: string, file: File, opts: { replace?: boolean; onProgress?: (fraction: number) => void } = {}): UploadHandle {
  const xhr = new XMLHttpRequest();
  const q = new URLSearchParams({ name: file.name });
  if (opts.replace) q.set("replace", "true");
  const done = new Promise<ReleaseAssetJson>((resolve, reject) => {
    xhr.open("POST", `/api/v1${releasesApi(owner, repo)}/${tagApi(tag)}/assets?${q}`);
    xhr.setRequestHeader("Content-Type", file.type || "application/octet-stream");
    xhr.setRequestHeader("Accept", "application/json");
    if (csrfToken()) xhr.setRequestHeader("X-Clawhammer-CSRF", csrfToken());
    xhr.upload.onprogress = (e) => e.lengthComputable && opts.onProgress?.(e.loaded / e.total);
    xhr.onload = () => {
      let body: { detail?: string; title?: string } = {};
      try { body = JSON.parse(xhr.responseText); } catch { /* not JSON */ }
      if (xhr.status >= 200 && xhr.status < 300) resolve(body as unknown as ReleaseAssetJson);
      else reject(new Error(body.detail ?? body.title ?? `Upload failed (${xhr.status})`));
    };
    xhr.onerror = () => reject(new Error("Upload failed: network error."));
    xhr.onabort = () => reject(new Error("Upload cancelled."));
    xhr.send(file);
  });
  return { done, cancel: () => xhr.abort() };
}
