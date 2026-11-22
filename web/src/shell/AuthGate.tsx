import { useEffect, type ReactNode } from "react";
import { gateRedirect } from "../lib/gate";
import { loadSession, useSession } from "../lib/session";
import { useNavigate, usePath } from "../router/hooks";

/**
 * Boot gate wrapped around the app in main.tsx: probes setup status and the session once,
 * then keeps the browser on a route that matches it (setup → /setup, signed out → /sign-in or /register,
 * signed in → away from the auth screens). Renders a loading note until the probe returns.
 */
export function AuthGate({ children }: { children: ReactNode }) {
  const { status } = useSession();
  const path = usePath();
  const navigate = useNavigate();
  const target = gateRedirect(status, path);
  useEffect(() => { void loadSession(); }, []);
  useEffect(() => { if (target) navigate(target, { replace: true }); }, [target, navigate]);
  if (status === "loading") return <div className="auth"><p className="sub" role="status">Loading…</p></div>;
  if (target) return null;
  return <>{children}</>;
}
