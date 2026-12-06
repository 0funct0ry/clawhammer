import { Icon } from "../icons/Icon";
import { lazy, Suspense, useEffect, useState } from "react";
import { CopyField } from "../components/CopyField";
import { Button } from "../components/ui/Button";
import { Input } from "../components/ui/Input";
import { Popover } from "../components/ui/Popover";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { PullStateChip } from "../components/PullStateChip";
import { ReviewStateChip } from "../components/ReviewStateChip";
import { Tabs } from "../components/Tabs";
import { AuthoredWith } from "../components/AuthoredWith";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { ago, type CompareDoc } from "../lib/browse";
import { issuesApi, type IssueDoc } from "../lib/issues";
import { pullPath, type PullStatus } from "../lib/pulls";
import type { ReviewOverview } from "../lib/reviews";
import { useUser } from "../lib/session";
import { NewActivityPill } from "../components/NewActivityPill";
import { useLiveActivity } from "../lib/useLiveActivity";
import { useApiGet } from "../lib/useApiGet";
import { LeaseChips } from "../components/LeaseChips";
import { RepoHead } from "../parts/RepoHead";
import { NotFound } from "./NotFound";
import { PrTrajectory } from "./PrTrajectory";
import { PlanPanel } from "../components/PlanPanel";
import { TrajectorySummaryChip } from "../components/TrajectorySummaryChip";
import type { Trajectory } from "../lib/trajectories";
const PullChecks = lazy(() => import("./PullChecks").then((m) => ({ default: m.PullChecks })));
import { CommitStatusIcon } from "../components/pipeline/CommitStatusIcon";
import { PullCommits } from "./PullCommits";
import { useKey } from "../lib/useKey";
import { PullConversation } from "./PullConversation";
import { PullFiles } from "./PullFiles";
import { RepoGate } from "./RepoGate";

/**
 * Pull Request page: title row with Edit and a "Code ▾" popover (checkout commands), state row with "wants to merge N commits into base from head"
 * and a copy button for the head branch, then Conversation · Commits · Checks · Files changed · Trajectory* tabs with counts (`tab` from the URL).
 */
export function PullDetail({ owner, repo, n, tab = "conversation" }: { owner: string; repo: string; n: number; tab?: string }) {
  const [agents] = useShowAgents();
  if (tab === "trajectory" && !agents) return <NotFound agentOff />;
  return (
    <RepoGate owner={owner} repo={repo}>
      {(d) => <DetailBody owner={owner} repo={repo} n={n} tab={tab} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function DetailBody({ owner, repo, n, tab, visibility }: { owner: string; repo: string; n: number; tab: string; visibility: string }) {
  const user = useUser();
  const [agents] = useShowAgents();
  const [rev, setRev] = useState(0);
  const [editTitle, setEditTitle] = useState<string | null>(null);
  const url = `${issuesApi(owner, repo)}/pulls/${n}`;
  const doc = useApiGet<IssueDoc>(`${url}?r=${rev}`);
  const status = useApiGet<PullStatus>(`${url}/status?r=${rev}`);
  const cmp = useApiGet<CompareDoc>(`${url}/compare?r=${rev}`);
  const reviews = useApiGet<ReviewOverview>(`${url}/reviews?r=${rev}`);
  const traj = useApiGet<Trajectory>(agents ? `${url}/trajectory?r=${rev}` : null);
  const refresh = () => setRev((r) => r + 1);
  const live = useLiveActivity({ types: ["pull.*", "issue.*", "comment.*", "review.*", "review_thread.*", "run.completed"], repo: `${owner}/${repo}` }, refresh, (e) => e.type.startsWith("run.") || e.data.number === n);
  useKey("e", () => doc.data && setEditTitle(doc.data.title), !!user && !!doc.data);
  // Mergeability is computed in the background: poll until the engine has answered.
  const unknown = status.data?.mergeable === "unknown";
  useEffect(() => {
    if (!unknown) return;
    const t = setTimeout(refresh, 1500);
    return () => clearTimeout(t);
  }, [unknown, rev]);

  if (doc.loading && !doc.data) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (doc.error?.status === 404) return <NotFound />;
  if (doc.error || !doc.data) return <div className="page"><p className="sub" role="alert">{doc.error?.message ?? "Could not load this Pull Request."}</p></div>;
  const i = doc.data;
  const p = i.pull;
  const b = pullPath(owner, repo, n);
  const tabs = [
    { id: "conversation", label: <><Icon name="smile" size={14} />Conversation</>, to: b, count: i.comment_count },
    { id: "commits", label: <><Icon name="commit" size={14} />Commits</>, to: `${b}/commits`, count: cmp.data?.commits.length ?? 0 },
    { id: "checks", label: <><Icon name="play" size={14} />Checks</>, to: `${b}/checks`, count: 0 },
    { id: "files", label: <><Icon name="file" size={14} />Files changed</>, to: `${b}/files`, count: cmp.data?.files.length ?? 0 },
    ...(agents ? [{ id: "trajectory", label: <><Icon name="sparkle" size={14} />Trajectory</>, to: `${b}/trajectory`, count: traj.data?.summary.steps ?? 0 }] : []),
  ];
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="pulls" visibility={visibility} />
      <NewActivityPill show={live.pending} onClick={live.apply} />
      {editTitle === null ? (
        <div className="flex flex-wrap items-start gap-2">
          <h1 className="h1 m-0 min-w-0 flex-1">{i.title} <span className="num">#{i.number}</span></h1>
          {user && <Button size="sm" variant="outline" onClick={() => setEditTitle(i.title)}>Edit</Button>}
          <Popover label="Check out this Pull Request" align="end" triggerClassName="h-7 rounded-md bg-primary px-2.5 text-xs font-semibold text-primary-foreground hover:bg-primary-hover" trigger={<>Code ▾</>}>
            <div className="grid w-80 gap-2">
              <b className="text-[13px]">Check out this Pull Request</b>
              <CopyField label="Checkout with the CLI" value={`clawhammer pr checkout ${i.number} --repo ${owner}/${repo}`} />
              {p && <CopyField label="Fetch the head branch" value={`git fetch ${window.location.origin}/${owner}/${repo}.git ${p.head_ref}`} />}
            </div>
          </Popover>
        </div>
      ) : (
        <div className="flex gap-2"><Input aria-label="Pull Request title" value={editTitle} onChange={(e) => setEditTitle(e.target.value)} autoFocus />
          <Button onClick={async () => { try { await api("PATCH", url, { title: editTitle }); setEditTitle(null); refresh(); } catch (e) { toast(errorText(e), "error"); } }}>Save</Button>
          <Button variant="outline" onClick={() => setEditTitle(null)}>Cancel</Button></div>
      )}
      <div className="row" style={{ margin: "8px 0 0", flexWrap: "wrap" }}>
        <PullStateChip issue={i} />{p?.check_state && <CommitStatusIcon state={p.check_state} title={`Checks: ${p.check_state}`} />}{!p?.merged_at && i.state === "open" && <ReviewStateChip state={reviews.data?.decision ?? p?.review_decision ?? ""} />}<Who k={i.author.slug} agent={i.author.kind === "agent"} />{i.author.kind === "agent" && <AuthoredWith slug={i.author.slug} />}{traj.data && <TrajectorySummaryChip summary={traj.data.summary} />}
        {p && <span className="hint">wants to merge {cmp.data?.commits.length ?? 0} commit{cmp.data?.commits.length === 1 ? "" : "s"} into <code>{p.base_ref}</code> from <code>{p.head_ref}</code>
          <LeaseChips owner={owner} repo={repo} kind="branch" targets={[p.head_ref]} /> <button type="button" className="linklike ml-1" aria-label="Copy head branch name" onClick={() => { void navigator.clipboard?.writeText(p.head_ref); toast("Copied"); }}>⧉</button>, opened {ago(i.created_at)}</span>}
      </div>
      <Tabs items={tabs} active={tab} extra={cmp.data && <><span className="text-success">+{cmp.data.files.reduce((n, f) => n + f.added, 0)}</span><span className="text-destructive">−{cmp.data.files.reduce((n, f) => n + f.deleted, 0)}</span></>} />
      {tab === "conversation" && <PlanPanel owner={owner} repo={repo} number={n} />}
      {tab === "conversation" && <PullConversation owner={owner} repo={repo} doc={i} status={status.data} user={user} overview={reviews.data} onChange={refresh} />}
      {tab === "commits" && <PullCommits owner={owner} repo={repo} commits={cmp.data?.commits ?? []} />}
      {tab === "checks" && <Suspense fallback={<p className="sub" role="status">Loading…</p>}><PullChecks owner={owner} repo={repo} number={i.number} /></Suspense>}
      {tab === "files" && (cmp.data ? <PullFiles url={url} compare={cmp.data} owner={owner} repo={repo} overview={reviews.data} user={user} authorSlug={i.author.slug}
        canWrite={status.data?.requirements.some((r) => r.code === "pull.write_access" && r.met)} onChange={refresh} /> : <p className="sub" role="status">Loading…</p>)}
      {tab === "trajectory" && <PrTrajectory owner={owner} repo={repo} number={n} trajectory={traj.data} loading={traj.loading} />}
    </div>
  );
}
