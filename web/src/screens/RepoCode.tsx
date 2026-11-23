import { useRepo } from "../lib/useRepo";
import { NotFound } from "./NotFound";
import { RepoHome } from "./RepoHome";

/**
 * `/{owner}/{repo}`: loads the real Repository. Found: RepoHome (empty-state quick setup or clone
 * info). Not found: the 404 page.
 */
export function RepoCode({ owner, repo, rest = "" }: { owner: string; repo: string; rest?: string }) {
  const s = useRepo(owner, repo);
  if (s.status === "loading") return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.status === "ok" && s.data) return <RepoHome data={s.data} rest={rest} />;
  if (s.status === "missing") return <NotFound />;
  return <div className="page"><p className="sub" role="alert">{s.error ?? "Could not load this Repository."}</p></div>;
}
