import { PendingTransferBanner } from "../components/repo/PendingTransferBanner";
import { ArchivedBanner } from "../components/repo/ArchivedBanner";
import { RepoActions } from "../components/repo/RepoActions";
import { HeaderBand } from "../components/layout/HeaderBand";
import { Badge } from "../components/ui/Badge";
import { useShowAgents } from "../lib/agentFeatures";
import { ago } from "../lib/browse";
import { useRepo } from "../lib/useRepo";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";

/**
 * Repository header band (mockup `bandRepo`): repo mark, owner/name, visibility and archived badges, Watch / Star / Fork
 * (Fork opens the fork page), description with topics, website and "updated" time, then the sub-nav tabs
 * Code · Issues · Pull Requests · Runs · Releases · Activity · Leases* · Settings. Counts come from GET /repos/{o}/{r}
 * (`counts`); zero counts are omitted. `visibility` overrides the loaded value right after a change. Leases appear only
 * with agent features on.
 */
export function RepoHead({ owner, repo, tab, visibility }: { owner: string; repo: string; tab: string; visibility?: string }) {
  const [agents] = useShowAgents();
  const info = useRepo(owner, repo);
  const nav = useNavigate();
  const d = info.data;
  const c = d?.counts;
  const n = (v?: number) => (v ? v : undefined);
  const b = `/${owner}/${repo}`;
  const vis = visibility ?? d?.repo.visibility;
  const f = d?.features;
  const items = [
    { id: "code", label: "Code", to: b, icon: "code" as const }, { id: "issues", label: "Issues", to: `${b}/issues`, count: n(c?.open_issues), icon: "issue" as const },
    { id: "pulls", label: "Pull Requests", to: `${b}/pulls`, count: n(c?.open_pulls), icon: "pr" as const }, { id: "runs", label: "Runs", to: `${b}/runs`, icon: "play" as const },
    { id: "releases", label: "Releases", to: `${b}/releases`, count: n(c?.releases), icon: "tag" as const }, { id: "activity", label: "Activity", to: `${b}/activity`, icon: "activity" as const },
    ...(agents ? [{ id: "leases", label: "Leases", to: `${b}/leases`, icon: "lease" as const }] : []),
    { id: "settings", label: "Settings", to: `${b}/settings`, icon: "settings" as const },
  ].filter((i) => !(i.id === "issues" && f?.issues === false) && !(i.id === "pulls" && f?.pulls === false) && !(i.id === "releases" && f?.releases === false) && !(i.id === "runs" && f?.pipelines === false));
  const soc = d?.social;
  const origin = d?.forked_from ? <span className="text-subtle">forked from <Link to={`/${d.forked_from.owner}/${d.forked_from.name}`}>{d.forked_from.owner}/{d.forked_from.name}</Link></span>
    : d?.generated_from ? <span className="text-subtle">generated from <Link to={`/${d.generated_from.owner}/${d.generated_from.name}`}>{d.generated_from.owner}/{d.generated_from.name}</Link></span> : null;
  const description = d && (origin || d.repo.description || soc?.topics.length || soc?.website || d.repo.pushed_at) ? (
    <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
      {origin}
      {d.repo.description && <span>{d.repo.description}</span>}
      {soc?.topics.map((t) => <Link key={t} to={`/explore/repos?topic=${encodeURIComponent(t)}`} className="rounded-full bg-primary-soft px-2 py-0.5 text-[11px] font-semibold text-primary no-underline">{t}</Link>)}
      {soc?.website && <a href={soc.website} rel="noopener noreferrer" className="text-primary">{soc.website.replace(/^https?:\/\//, "")}</a>}
      {d.repo.pushed_at && <span className="text-subtle">updated {ago(d.repo.pushed_at)}</span>}
    </span>
  ) : undefined;
  return (
    <>
    <HeaderBand bleed
      leading={<span aria-hidden className="grid size-9 flex-none place-items-center rounded-md bg-gradient-to-br from-primary to-agent text-base font-extrabold uppercase text-white shadow-md">{repo[0]}</span>}
      title={<span className="flex flex-wrap items-center gap-2"><Link to={`/${owner}`} className="font-medium text-muted-foreground no-underline">{owner}</Link><span className="text-subtle">/</span><Link to={b} className="text-foreground no-underline">{repo}</Link>
        {vis && <Badge variant="outline">{vis}</Badge>}{d?.repo.is_archived && <Badge variant="warning">archived</Badge>}</span>}
      actions={d && <RepoActions owner={owner} repo={repo} social={soc} template={d.repo.is_template} />}
      description={description}
      tabs={items.map(({ id, label, count, icon }) => ({ id, label, count, icon }))} tab={tab} onTab={(id) => nav(items.find((i) => i.id === id)?.to ?? b)} tabsLabel="Repository"
    />
    <PendingTransferBanner owner={owner} repo={repo} />
    <ArchivedBanner archived={d?.repo.is_archived} at={d?.repo.archived_at} />
    </>
  );
}
