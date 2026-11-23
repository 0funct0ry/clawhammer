import { Icon } from "../../icons/Icon";
import { humanSize } from "../../lib/browse";
import type { RepoStats } from "../../lib/repos";
import { Link } from "../../router/Link";

/** Strip above the file table: commits (links to History), branches, tags (link to their lists) and the repository size. */
export function SummaryBar({ base, refName, stats, size }: { base: string; refName: string; stats?: RepoStats; size: number }) {
  return (
    <div role="group" aria-label="Repository summary" className="mb-3 flex flex-wrap items-center gap-x-5 gap-y-1 text-[13px] text-muted-foreground">
      {stats && <Link to={`${base}/commits/${refName}`} className="flex items-center gap-1.5 no-underline"><Icon name="commit" size={14} /><b className="text-foreground">{stats.commits}</b> commit{stats.commits === 1 ? "" : "s"}</Link>}
      {stats && <Link to={`${base}/branches`} className="flex items-center gap-1.5 no-underline"><Icon name="branch" size={14} /><b className="text-foreground">{stats.branches}</b> branch{stats.branches === 1 ? "" : "es"}</Link>}
      {stats && <Link to={`${base}/tags`} className="flex items-center gap-1.5 no-underline"><Icon name="tag" size={14} /><b className="text-foreground">{stats.tags}</b> tag{stats.tags === 1 ? "" : "s"}</Link>}
      <span className="flex items-center gap-1.5"><Icon name="file" size={14} />{humanSize(size)}</span>
    </div>
  );
}
