import { useState } from "react";
import { HeaderBand } from "../components/layout/HeaderBand";
import { PageContainer } from "../components/layout/PageContainer";
import { Avatar } from "../components/ui/Avatar";
import { Segmented } from "../components/ui/Segmented";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { agentPath, type Agent } from "../lib/agents";
import { greeting } from "../lib/greeting";
import type { IssuePage } from "../lib/issues";
import { useUser } from "../lib/session";
import { useLiveRev } from "../lib/useLiveRev";
import { useApiGet } from "../lib/useApiGet";
import { Link } from "../router/Link";
import { ActivityFeed } from "../parts/ActivityFeed";
import { ContextSwitcher } from "../parts/ContextSwitcher";
import { Kpi } from "../parts/Kpi";
import { OrgList } from "../parts/OrgList";
import { RepoList } from "../parts/RepoList";
import { EmptyState } from "../components/ui/EmptyState";
import { Card } from "../components/ui/Card";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";

/**
 * Dashboard (`/`): header band with greeting and KPIs (review requested, assigned Issues, Run pass rate and active Agents*),
 * a context switcher (you or an Organization), the activity feed on the left, and Repositories, Organizations and Agent
 * cards* on the right. Active Agents and Agent activity list the Agents you own or sponsor.
 */
export function Home() {
  const user = useUser();
  const [agents] = useShowAgents();
  const [context, setContext] = useState("me");
  const [view, setView] = useState("all");
  const g = greeting();
  const liveRev = useLiveRev({ types: ["issue.*", "pull.*", "review.*"] });
  const review = useApiGet<IssuePage>(`/search/pulls?q=${encodeURIComponent("is:open review-requested:@me")}&limit=1&n=${liveRev}`);
  const assigned = useApiGet<IssuePage>(`/search/issues?q=${encodeURIComponent("is:open assignee:@me")}&limit=1&n=${liveRev}`);
  const myAgents = useApiGet<{ agents: Agent[] }>(agents ? "/user/agents" : null);
  const name = user?.display_name ?? "there";
  return (
    <>
      <HeaderBand hero leading={<Avatar name={name} size="lg" />} title={`${g.hello}, ${name.split(" ")[0]}`} description={`${g.date}.`}
        actions={<>
          <Kpi label="Review requested" value={review.data?.open_count} />
          <Kpi label="Assigned Issues" value={assigned.data?.open_count} />
          <Kpi label="Runs passing (7d)" value="–" />
          {agents && <Kpi label="Active Agents" value={myAgents.data?.agents.filter((a) => !a.paused).length ?? 0} tone="agent" />}
        </>} />
      <PageContainer>
        <div className="grid items-start gap-6 lg:grid-cols-[1fr_320px]">
          <div className="grid gap-4">
            <div className="flex flex-wrap items-center gap-3">
              <ContextSwitcher value={context} onChange={setContext} />
              <span className="text-[12.5px] text-muted-foreground">Dashboard context: you, or an Organization</span>
              <span className="flex-1" />
              <Segmented label="Activity filter" options={[{ value: "all", label: "All activity" }, { value: "mine", label: "Mine" }]} value={view} onChange={setView} />
            </div>
            {agents && (
              <Card><CardHeader><CardTitle>Plans awaiting your decision</CardTitle></CardHeader><CardContent><EmptyState icon="bot" title="No Plans awaiting a decision" /></CardContent></Card>
            )}
            <ActivityFeed context={context} mine={view === "mine"} me={user?.username ?? ""} />
          </div>
          <div className="grid gap-4">
            <RepoList owner={context === "me" ? undefined : context} />
            <OrgList />
            {agents && (
              <Card><CardHeader><CardTitle>Agent activity</CardTitle></CardHeader><CardContent>
                {myAgents.data && myAgents.data.agents.length > 0
                  ? <ul className="m-0 grid list-none gap-2 p-0">{myAgents.data.agents.map((a) => <li key={a.id} className="flex items-center justify-between"><Link to={agentPath(a)}><Who k={a.slug} agent /></Link><span className="text-[12.5px] text-muted-foreground">{a.paused ? "paused" : "active"} · @{a.sponsor}</span></li>)}</ul>
                  : <EmptyState icon="bot" title="No Agent activity yet" />}
              </CardContent></Card>
            )}
          </div>
        </div>
      </PageContainer>
    </>
  );
}
