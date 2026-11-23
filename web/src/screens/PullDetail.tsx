import { useEffect, useState } from "react";
import { PullStateChip } from "../components/PullStateChip";
import { ReviewStateChip } from "../components/ReviewStateChip";
import { Tabs } from "../components/Tabs";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { ago, type CompareDoc } from "../lib/browse";
import { issuesApi, type IssueDoc } from "../lib/issues";
import { pullPath, type PullStatus } from "../lib/pulls";
import type { ReviewOverview } from "../lib/reviews";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { NotFound } from "./NotFound";
import { PrTrajectory } from "./PrTrajectory";
import { PullChecks } from "./PullChecks";
import { PullCommits } from "./PullCommits";
import { PullConversation } from "./PullConversation";
import { PullDetailMock } from "./PullDetailMock";
import { PullFiles } from "./PullFiles";
import { RepoGate } from "./RepoGate";

/** Pull Request page: title and state row, then Conversation · Commits · Checks · Files · Trajectory* tabs (`tab` from the URL). The demo Organization keeps the mockup page. */
export function PullDetail({ owner, repo, n, tab = "conversation" }: { owner: string; repo: string; n: number; tab?: string }) {
  const [agents] = useShowAgents();
  if (tab === "trajectory" && !agents) return <NotFound agentOff />;
  return (
    <RepoGate owner={owner} repo={repo} mock={<PullDetailMock owner={owner} repo={repo} n={n} tab={tab} />}>
      {(d) => <DetailBody owner={owner} repo={repo} n={n} tab={tab} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function DetailBody({ owner, repo, n, tab, visibility }: { owner: string; repo: string; n: number; tab: string; visibility: string }) {
  const user = useUser();
  const [agents] = useShowAgents();
  const [rev, setRev] = useState(0);
  const url = `${issuesApi(owner, repo)}/pulls/${n}`;
  const doc = useApiGet<IssueDoc>(`${url}?r=${rev}`);
  const status = useApiGet<PullStatus>(`${url}/status?r=${rev}`);
  const cmp = useApiGet<CompareDoc>(`${url}/compare?r=${rev}`);
  const reviews = useApiGet<ReviewOverview>(`${url}/reviews?r=${rev}`);
  const refresh = () => setRev((r) => r + 1);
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
    { id: "conversation", label: "Conversation", to: b, count: i.comment_count },
    { id: "commits", label: "Commits", to: `${b}/commits`, count: cmp.data?.commits.length ?? 0 },
    { id: "checks", label: "Checks", to: `${b}/checks`, count: 0 },
    { id: "files", label: "Files", to: `${b}/files`, count: cmp.data?.files.length ?? 0 },
    ...(agents ? [{ id: "trajectory", label: "Trajectory", to: `${b}/trajectory`, count: 0 }] : []),
  ];
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="pulls" visibility={visibility} />
      <h1 className="h1">{i.title} <span className="num">#{i.number}</span></h1>
      <div className="row" style={{ margin: "8px 0 0", flexWrap: "wrap" }}>
        <PullStateChip issue={i} />{!p?.merged_at && i.state === "open" && <ReviewStateChip state={reviews.data?.decision ?? p?.review_decision ?? ""} />}<Who k={i.author.slug} />
        {p && <span className="hint">wants to merge {cmp.data?.commits.length ?? 0} commit{cmp.data?.commits.length === 1 ? "" : "s"} into <code>{p.base_ref}</code> from <code>{p.head_ref}</code>, opened {ago(i.created_at)}</span>}
      </div>
      <Tabs items={tabs} active={tab} />
      {tab === "conversation" && <PullConversation owner={owner} repo={repo} doc={i} status={status.data} user={user} overview={reviews.data} onChange={refresh} />}
      {tab === "commits" && <PullCommits owner={owner} repo={repo} commits={cmp.data?.commits ?? []} />}
      {tab === "checks" && <PullChecks />}
      {tab === "files" && (cmp.data ? <PullFiles url={url} compare={cmp.data} owner={owner} repo={repo} overview={reviews.data} user={user} authorSlug={i.author.slug}
        canWrite={status.data?.requirements.some((r) => r.code === "pull.write_access" && r.met)} onChange={refresh} /> : <p className="sub" role="status">Loading…</p>)}
      {tab === "trajectory" && <PrTrajectory />}
    </div>
  );
}
