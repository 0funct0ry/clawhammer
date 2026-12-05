/** Typed JSON client for /api/v1 (cookie session + CSRF double-submit, problem+json errors). */

/** A failed API call; `rule` is the stable machine-readable code from the problem document. */
export class ApiError extends Error {
  constructor(public status: number, public rule: string, message: string, public retryAfter?: number) {
    super(message);
  }
}

let csrf = "";
/** Remember the CSRF token returned by sign-in / GET /user; sent on unsafe requests. */
export function setCsrf(token: string) { csrf = token; }
/** The current CSRF token, for requests made outside `api` (streamed uploads). */
export const csrfToken = () => csrf;

/** Performs a JSON request (a Blob body, such as an avatar File, is sent as-is) and returns the parsed body (undefined for 204). Throws ApiError on non-2xx. */
export async function api<T = unknown>(method: string, path: string, body?: unknown, extraHeaders?: Record<string, string>): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json", ...extraHeaders };
  const form = typeof FormData !== "undefined" && body instanceof FormData;
  const raw = form || (typeof Blob !== "undefined" && body instanceof Blob);
  if (body !== undefined && !raw) headers["Content-Type"] = "application/json";
  if (method !== "GET" && csrf) headers["X-Clawhammer-CSRF"] = csrf;
  const res = await fetch(`/api/v1${path}`, { method, headers, credentials: "same-origin", body: body === undefined ? undefined : raw ? (body as Blob | FormData) : JSON.stringify(body) });
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let data: unknown;
  try { data = text ? JSON.parse(text) : undefined; } catch { data = undefined; }
  if (!res.ok) {
    const p = (data ?? {}) as { rule?: string; detail?: string; title?: string };
    const ra = Number(res.headers.get("Retry-After")) || undefined;
    throw new ApiError(res.status, p.rule ?? "error", p.detail ?? p.title ?? `${res.status} ${res.statusText}`, ra);
  }
  return data as T;
}
