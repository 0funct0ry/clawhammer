import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { CommitBars } from "../components/repo/CommitBars";
import { PulseStats } from "../components/repo/PulseStats";
import { Card } from "../components/ui/Card";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { Select } from "../components/ui/Select";
import { Tabs } from "../components/ui/Tabs";
import type { ActivityDoc, ActivityPeriod } from "../lib/activity";
import { repoApi, repoBase } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { RepoGate } from "./RepoGate";

const periods = [
  { value: "day", label: "Period: 1 day" }, { value: "week", label: "Period: 1 week" },
  { value: "month", label: "Period: 1 month" }, { value: "year", label: "Period: 1 year" },
];

/**
 * Repository Activity (mockup `repo/activity`): Pulse (period select, four stat cards, summary sentence and commit
 * bars), Contributors and Code frequency, all from GET /repos/{o}/{r}/activity?period=.
 */
export function RepoActivity({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <ActivityBody owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}

function ActivityBody({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const [period, setPeriod] = useState<ActivityPeriod>("week");
  const [view, setView] = useState("pulse");
  const s = useApiGet<ActivityDoc>(`${repoApi(owner, repo)}/activity?period=${period}`);
  const doc = s.data;
  const range = doc ? `${new Date(doc.since).toLocaleDateString(undefined, { month: "short", day: "numeric" })} – ${new Date().toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" })}` : "";
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="activity" visibility={visibility} />
      <div className="page">
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <h2 className="m-0 flex-1 text-base font-semibold">{range || "Activity"}</h2>
          <Select label="Period" options={periods} value={period} onChange={(v) => setPeriod(v as ActivityPeriod)} className="w-44" />
        </div>
        <Tabs label="Activity views" value={view} onChange={setView} tabs={[{ id: "pulse", label: "Pulse" }, { id: "contributors", label: "Contributors" }, { id: "frequency", label: "Code frequency" }]} />
        {s.loading && !doc && <p className="sub" role="status">Loading…</p>}
        {s.error && <BrowseError error={s.error} home={repoBase(owner, repo)} />}
        {doc && view === "pulse" && (
          <div role="tabpanel" aria-labelledby="tab-pulse" className="mt-4 grid gap-4">
            <PulseStats doc={doc} />
            <Card><CardHeader><CardTitle>Summary</CardTitle></CardHeader>
              <CardContent><p className="m-0">{doc.summary}</p><div className="mt-4"><CommitBars items={doc.daily} /></div></CardContent></Card>
          </div>
        )}
        {doc && view === "contributors" && (
          <div role="tabpanel" aria-labelledby="tab-contributors" className="mt-4">
            <Card><CardHeader><CardTitle>Contributors</CardTitle></CardHeader><CardContent>
              {doc.contributors.length === 0 ? <p className="m-0 text-muted-foreground">No commits in this period.</p> : (
                <ul className="m-0 list-none p-0">{doc.contributors.map((c) => <li key={c.email} className="flex items-center gap-2 border-b border-border py-2 last:border-0"><span className="flex-1 font-semibold">{c.name}</span><span className="text-muted-foreground">{c.commits} commit{c.commits === 1 ? "" : "s"}</span></li>)}</ul>
              )}
            </CardContent></Card>
          </div>
        )}
        {doc && view === "frequency" && (
          <div role="tabpanel" aria-labelledby="tab-frequency" className="mt-4">
            <Card><CardHeader><CardTitle>Commits per week on {doc.branch}</CardTitle></CardHeader><CardContent>
              {doc.frequency.length === 0 ? <p className="m-0 text-muted-foreground">No commits in this period.</p> : <CommitBars items={doc.frequency.map((w) => ({ date: w.week, commits: w.commits }))} />}
            </CardContent></Card>
          </div>
        )}
      </div>
    </>
  );
}
