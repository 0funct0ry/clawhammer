import { Icon, type IconName } from "../../icons/Icon";
import { humanSize } from "../../lib/browse";
import type { RepoStats } from "../../lib/repos";
import { Link } from "../../router/Link";

const cell = "flex h-[38px] items-center justify-center gap-[7px] border-l border-border-subtle text-muted-foreground no-underline first:border-l-0 hover:bg-accent hover:text-foreground hover:no-underline";

/** Four-cell card above the file table: commits (links to History), branches, tags (link to their lists) and the repository size. */
export function SummaryBar({ base, refName, stats, size }: { base: string; refName: string; stats?: RepoStats; size: number }) {
  const link = (to: string, icon: IconName, n: number, one: string, many: string) => (
    <Link to={to} className={cell}><Icon name={icon} size={14} /><b className="font-bold text-foreground">{n}</b> {n === 1 ? one : many}</Link>
  );
  return (
    <div role="group" aria-label="Repository summary" className="mb-3.5 grid grid-cols-2 overflow-hidden rounded-lg border border-border bg-card shadow-sm sm:grid-cols-4">
      {stats && link(`${base}/commits/${refName}`, "commit", stats.commits, "commit", "commits")}
      {stats && link(`${base}/branches`, "branch", stats.branches, "branch", "branches")}
      {stats && link(`${base}/tags`, "tag", stats.tags, "tag", "tags")}
      <span className={cell}><Icon name="database" size={14} />{humanSize(size)}</span>
    </div>
  );
}
