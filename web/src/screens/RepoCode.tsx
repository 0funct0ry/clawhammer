import { lazy, Suspense } from "react";
import { useRepo } from "../lib/useRepo";
import { NotFound } from "./NotFound";
import { RepoHome } from "./RepoHome";
const RepoStateBanner = lazy(() => import("./RepoStateBanner").then((m) => ({ default: m.RepoStateBanner })));

/**
 * `/{owner}/{repo}`: loads the real Repository. Found: RepoHome (empty-state quick setup or clone
 * info). Not found: the 404 page.
 */
export function RepoCode({ owner, repo, rest = "" }: { owner: string; repo: string; rest?: string }) {
  const s = useRepo(owner, repo);
  if (s.status === "loading") return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.status === "ok" && s.data) return <>{(s.data.repo.is_mirror || (s.data.repo as { migration_state?: string }).migration_state) && <Suspense fallback={null}><RepoStateBanner repo={s.data.repo as never} /></Suspense>}<RepoHome data={s.data} rest={rest} /></>;
  if (s.status === "missing") return <NotFound />;
  return <div className="page"><p className="sub" role="alert">{s.error ?? "Could not load this Repository."}</p></div>;
}
