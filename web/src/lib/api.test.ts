import { api, ApiError, setCsrf } from "./api";
import { mockFetch } from "../test-utils/mockFetch";

afterEach(() => { setCsrf(""); });

it("sends JSON and the CSRF header on unsafe methods only", async () => {
  const calls = mockFetch({ "PATCH /api/v1/user": { body: { ok: 1 } }, "GET /api/v1/user": { body: {} } });
  setCsrf("tok");
  await api("PATCH", "/user", { a: 1 });
  await api("GET", "/user");
  const h = (i: number) => calls[i]!.init!.headers as Record<string, string>;
  expect(h(0)["X-Clawhammer-CSRF"]).toBe("tok");
  expect(h(0)["Content-Type"]).toBe("application/json");
  expect(h(1)["X-Clawhammer-CSRF"]).toBeUndefined();
});

it("returns undefined for 204", async () => {
  mockFetch({ "POST /api/v1/auth/sign-out": { status: 204 } });
  expect(await api("POST", "/auth/sign-out")).toBeUndefined();
});

it("throws ApiError with the problem rule, detail and Retry-After", async () => {
  mockFetch({ "POST /api/v1/auth/sign-in": { status: 429, body: { rule: "auth.locked", detail: "slow down" }, headers: { "Retry-After": "30" } } });
  await expect(api("POST", "/auth/sign-in", {})).rejects.toMatchObject({ status: 429, rule: "auth.locked", message: "slow down", retryAfter: 30 });
  await expect(api("POST", "/auth/sign-in", {})).rejects.toBeInstanceOf(ApiError);
});
