import { createContext, useCallback, useEffect, useMemo, useState, type ReactNode } from "react";

export interface RouterState {
  path: string;
  navigate: (to: string, opts?: { replace?: boolean }) => void;
}

export const RouterContext = createContext<RouterState>({ path: "/", navigate: () => {} });

/** Provides the current pathname and `navigate()` using the History API. Wrap the app once. */
export function Router({ children }: { children: ReactNode }) {
  const [path, setPath] = useState(() => window.location.pathname);
  useEffect(() => {
    const on = () => setPath(window.location.pathname);
    window.addEventListener("popstate", on);
    return () => window.removeEventListener("popstate", on);
  }, []);
  const navigate = useCallback((to: string, opts?: { replace?: boolean }) => {
    if (opts?.replace) window.history.replaceState(null, "", to);
    else window.history.pushState(null, "", to);
    setPath(to.split("?")[0]);
    window.scrollTo?.(0, 0);
  }, []);
  const value = useMemo(() => ({ path, navigate }), [path, navigate]);
  return <RouterContext.Provider value={value}>{children}</RouterContext.Provider>;
}
