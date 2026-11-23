import type { ReactNode } from "react";
import type { RepoResponse } from "../lib/repos";
import { useRepo } from "../lib/useRepo";
import { NotFound } from "./NotFound";

/**
 * Loads the real Repository for a code-browser screen and renders `children(data)` once found.
 * A missing (or invisible) Repository is the 404 page.
 */
export function RepoGate({ owner, repo, children }: { owner: string; repo: string; children: (d: RepoResponse) => ReactNode }) {
  const s = useRepo(owner, repo);
  if (s.status === "loading") return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.status === "ok" && s.data) return <>{children(s.data)}</>;
  if (s.status === "missing") return <NotFound />;
  return <div className="page"><p className="sub" role="alert">{s.error ?? "Could not load this Repository."}</p></div>;
}
