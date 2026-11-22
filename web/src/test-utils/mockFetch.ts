import { vi } from "vitest";

export interface MockRoute { status?: number; body?: unknown; headers?: Record<string, string> }
export type MockRoutes = Record<string, MockRoute | ((init: RequestInit | undefined) => MockRoute)>;

/** Replaces global fetch with a router keyed "METHOD /api/v1/path"; unknown routes answer 404. Returns the call log. */
export function mockFetch(routes: MockRoutes) {
  const calls: { key: string; init?: RequestInit }[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    const key = `${init?.method ?? "GET"} ${String(url).replace(/\?.*$/, "")}`;
    calls.push({ key, init });
    const r = routes[key];
    const res = typeof r === "function" ? r(init) : r;
    const status = res?.status ?? (r ? 200 : 404);
    const text = status === 204 ? null : JSON.stringify(res?.body ?? (r ? {} : { rule: "api.not_found", title: "Not found" }));
    return new Response(text, { status, headers: res?.headers });
  }));
  return calls;
}
