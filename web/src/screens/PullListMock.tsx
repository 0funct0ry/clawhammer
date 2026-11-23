import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { StatusIcon } from "../components/StatusIcon";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { PULLS, person } from "../mock/data";

/** Mock Pull Request list, kept for the demo Organization (mockup `V.pulls`): state icon, title, author (agent with Sponsor), branch, review chip, check status and avatar. */
export function PullListMock({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="pulls" />
      <Box plain title={<><b>6 open</b><span className="hint">131 merged</span></>}>
        <div className="list">
          {PULLS.map((p) => (
            <Link key={p.n} to={`/${owner}/${repo}/pulls/${p.n}`} data-row="">
              <StatusIcon s={p.draft ? "draft" : "pr"} />
              <div style={{ minWidth: 0 }}><div className="t">{p.t}</div><div className="m">#{p.n} by {p.agent && agents ? `${p.by} (agent, sponsored by ${person(person(p.by)!.sponsor!)?.name})` : person(p.by)?.name}, {p.age}, <code>{p.br}</code></div></div>
              <span className="end"><Chip tone={p.rv === "approved" ? "ok" : p.rv === "changes requested" ? "bronze" : "ghost"}>{p.rv}</Chip><StatusIcon s={p.st} /><Avatar who={p.by} sm /></span>
            </Link>
          ))}
        </div>
      </Box>
    </div>
  );
}
