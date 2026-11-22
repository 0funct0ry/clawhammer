import type { SessionState } from "./session";

/** Where the boot gate must send the browser for a given session status and path (null = stay). */
export function gateRedirect(status: SessionState["status"], path: string): string | null {
  switch (status) {
    case "setup": return path === "/setup" ? null : "/setup";
    case "anon": return path === "/sign-in" || path === "/register" ? null : "/sign-in";
    case "authed": return ["/sign-in", "/setup", "/register"].includes(path) ? "/" : null;
    default: return null;
  }
}
