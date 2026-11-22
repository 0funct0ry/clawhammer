import type { ReactNode } from "react";
import { ORG } from "../mock/data";
import type { RepoResponse } from "../lib/repos";
import { useRepo } from "../lib/useRepo";
import { NotFound } from "./NotFound";

/**
 * Loads the real Repository for a code-browser screen and renders `children(data)` once found.
 * A missing Repository under the demo Organization renders `mock` (until Organizations are real,
 * M6); anywhere else it is the 404 page.
 */
export function RepoGate({ owner, repo, mock, children }: { owner: string; repo: string; mock?: ReactNode; children: (d: RepoResponse) => ReactNode }) {
  const s = useRepo(owner, repo);
  if (s.status === "loading") return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.status === "ok" && s.data) return <>{children(s.data)}</>;
  if (s.status === "missing") return owner === ORG && mock ? <>{mock}</> : <NotFound />;
  return <div className="page"><p className="sub" role="alert">{s.error ?? "Could not load this Repository."}</p></div>;
}
