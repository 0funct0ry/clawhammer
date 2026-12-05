import { setShowAgents } from "./agentFeatures";
import { api, ApiError, setCsrf } from "./api";
import { createStore } from "./store";
import { applyTheme } from "./theme";

/** The user's stored theme follows them to every browser: apply it when the user loads. */
const follow = (u: User) => { if (u.theme) applyTheme(u.theme); };

/** The signed-in user as returned by GET /user. */
export interface User {
  id: string;
  username: string;
  display_name: string;
  email?: string;
  is_site_admin: boolean;
  created_at: string;
  bio?: string;
  website?: string;
  location?: string;
  theme?: "system" | "light" | "dark";
  tab_size?: number;
  diff_view?: "unified" | "split";
}

export interface SessionState {
  /** loading: boot probe pending; setup: first-run setup not done; anon: signed out; authed: signed in. */
  status: "loading" | "setup" | "anon" | "authed";
  user?: User;
  registration?: "open" | "invite" | "closed";
}

export const sessionStore = createStore<SessionState>({ status: "loading" });
/** React hook for the session state. */
export const useSession = sessionStore.use;
/** Current user, or undefined when signed out. */
export const useUser = () => useSession().user;

interface SessionBody { user: User; csrf: string }

/** Marks the session authenticated after sign-in, setup or registration. */
export function setSession(b: SessionBody) {
  setCsrf(b.csrf);
  follow(b.user);
  sessionStore.set((s) => ({ ...s, status: "authed", user: b.user }));
}

/** Updates the cached user (e.g. after a profile edit). */
export function setUser(user: User) { sessionStore.set((s) => ({ ...s, user })); }

/** Boot probe: is setup done, and is there a valid session? */
export async function loadSession(): Promise<void> {
  try {
    const st = await api<{ complete: boolean }>("GET", "/setup/status");
    if (!st.complete) { sessionStore.set({ status: "setup" }); return; }
    let registration: SessionState["registration"];
    try {
      const meta = await api<{ registration: SessionState["registration"]; features?: { agents?: boolean } }>("GET", "/meta");
      registration = meta.registration;
      setShowAgents(meta.features?.agents === true);
    } catch { /* optional */ }
    try {
      const b = await api<SessionBody>("GET", "/user");
      setCsrf(b.csrf);
      follow(b.user);
      sessionStore.set({ status: "authed", user: b.user, registration });
    } catch (e) {
      if (!(e instanceof ApiError) || e.status !== 401) throw e;
      sessionStore.set({ status: "anon", registration });
    }
  } catch {
    sessionStore.set({ status: "anon" });
  }
}

/** Signs in with a username or email. Throws ApiError (401 bad credentials, 429 locked). */
export async function signIn(login: string, password: string) {
  setSession(await api<SessionBody>("POST", "/auth/sign-in", { login, password }));
}

/** Ends the session on the server and locally. */
export async function signOut() {
  try { await api("POST", "/auth/sign-out"); } catch { /* already signed out */ }
  setCsrf("");
  sessionStore.set((s) => ({ status: "anon", registration: s.registration }));
}
