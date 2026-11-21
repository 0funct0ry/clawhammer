import { matchPath } from "./router/match";
import { usePath } from "./router/hooks";
import { routes } from "./routes";
import { AppShell } from "./shell/AppShell";
import { NotFound } from "./screens/NotFound";

/** Resolves the current path against the route table and wraps the result in the app shell unless the route is `bare`. */
export function App() {
  const path = usePath();
  for (const r of routes) {
    const params = matchPath(r.pattern, path);
    if (params) return r.bare ? <>{r.render(params)}</> : <AppShell>{r.render(params)}</AppShell>;
  }
  return <AppShell><NotFound /></AppShell>;
}
