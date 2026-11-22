import { loadSession, sessionStore, signIn, signOut } from "./session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };

it("setup incomplete -> setup", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: false } } });
  await loadSession();
  expect(sessionStore.get().status).toBe("setup");
});

it("complete + 401 -> anon with registration mode", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: true } }, "GET /api/v1/meta": { body: { registration: "invite" } }, "GET /api/v1/user": { status: 401, body: { rule: "auth.required" } } });
  await loadSession();
  expect(sessionStore.get()).toMatchObject({ status: "anon", registration: "invite" });
});

it("complete + session -> authed; sign out -> anon", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: true } }, "GET /api/v1/user": { body: { user, csrf: "c" } }, "POST /api/v1/auth/sign-out": { status: 204 } });
  await loadSession();
  expect(sessionStore.get()).toMatchObject({ status: "authed", user: { username: "bob" } });
  await signOut();
  expect(sessionStore.get().status).toBe("anon");
});

it("signIn stores the user", async () => {
  mockFetch({ "POST /api/v1/auth/sign-in": { body: { user, csrf: "c2" } } });
  await signIn("bob", "pw");
  expect(sessionStore.get().user?.username).toBe("bob");
});
