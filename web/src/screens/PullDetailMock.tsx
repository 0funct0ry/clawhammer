import { Chip } from "../components/Chip";
import { StatusIcon } from "../components/StatusIcon";
import { Tabs } from "../components/Tabs";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { PULLS } from "../mock/data";
import { NotFound } from "./NotFound";
import { PrChecks } from "./PrChecks";
import { PrCommits } from "./PrCommits";
import { PrConversation } from "./PrConversation";
import { PrFiles } from "./PrFiles";
import { PrTrajectory } from "./PrTrajectory";

/** Mock Pull Request page for the demo Organization (mockup `V.pr`, #57): title, state row with Lease chip*, and Conversation · Commits · Checks · Files · Trajectory* tabs (`tab` from the URL). */
export function PullDetailMock({ owner, repo, n, tab = "conversation" }: { owner: string; repo: string; n: number; tab?: string }) {
  const [agents] = useShowAgents();
  if (tab === "trajectory" && !agents) return <NotFound agentOff />;
  const pr = PULLS.find((p) => p.n === n) ?? PULLS[0];
  const b = `/${owner}/${repo}/pulls/${pr.n}`;
  const tabs = [
    { id: "conversation", label: "Conversation", to: b, count: 5 }, { id: "commits", label: "Commits", to: `${b}/commits`, count: 2 },
    { id: "checks", label: "Checks", to: `${b}/checks`, count: 4 }, { id: "files", label: "Files", to: `${b}/files`, count: 3 },
    ...(agents ? [{ id: "trajectory", label: "Trajectory", to: `${b}/trajectory`, count: 13 }] : []),
  ];
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="pulls" />
      <h1 className="h1">{pr.t} <span className="num">#{pr.n}</span></h1>
      <div className="row" style={{ margin: "8px 0 0", flexWrap: "wrap" }}>
        <Chip tone="ok"><StatusIcon s={pr.draft ? "draft" : "pr"} /> {pr.draft ? "Draft" : "Open"}</Chip><Who k={pr.by} />
        <span className="hint">wants to merge 2 commits into <code>main</code> from <code>{pr.br}</code></span>
        {agents && pr.agent && <Chip tone="bronze">Lease #42</Chip>}
      </div>
      <Tabs items={tabs} active={tab} />
      {tab === "conversation" && <PrConversation />}
      {tab === "commits" && <PrCommits />}
      {tab === "checks" && <PrChecks />}
      {tab === "files" && <PrFiles />}
      {tab === "trajectory" && <PrTrajectory />}
    </div>
  );
}
