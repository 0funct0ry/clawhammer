import { sessionStore, type User } from "../lib/session";

/** Seeds the session store with a signed-in user (default: the admin "daniel" used by the mock data). */
export function signInAs(over: Partial<User> = {}) {
  const user: User = { id: "01DANIEL", username: "daniel", display_name: "Daniel Brooks", email: "daniel@northwind.dev", is_site_admin: true, created_at: "", ...over };
  sessionStore.set({ status: "authed", user, registration: "invite" });
  return user;
}
