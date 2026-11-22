import { ORG } from "../mock/data";
import { useRepo } from "../lib/useRepo";
import { NotFound } from "./NotFound";
import { RepoCodeMock } from "./RepoCodeMock";
import { RepoHome } from "./RepoHome";

/**
 * `/{owner}/{repo}`: loads the real Repository. Found: RepoHome (empty-state quick setup or clone
 * info). Not found under the demo Organization: the mock code page, until Organizations (M6) and
 * the code browser (M5) are real. Anything else: the 404 page.
 */
export function RepoCode({ owner, repo, rest = "" }: { owner: string; repo: string; rest?: string }) {
  const s = useRepo(owner, repo);
  if (s.status === "loading") return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.status === "ok" && s.data) return <RepoHome data={s.data} rest={rest} />;
  if (s.status === "missing") return owner === ORG ? <RepoCodeMock owner={owner} repo={repo} /> : <NotFound />;
  return <div className="page"><p className="sub" role="alert">{s.error ?? "Could not load this Repository."}</p></div>;
}
