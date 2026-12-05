import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { Who } from "../components/Who";
import { agentPath, type Agent } from "../lib/agents";
import { useShowAgents } from "../lib/agentFeatures";
import { useApiGet } from "../lib/useApiGet";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";

/**
 * Agents* (`/agents`, `/{owner}/-/agents`; agent features only): the Agents of an Organization or
 * account (`owner`), or the ones you own or sponsor when `owner` is absent. Each row links to the
 * Agent profile.
 */
export function AgentsList({ owner }: { owner?: string }) {
  const [agents] = useShowAgents();
  const r = useApiGet<{ agents: Agent[] }>(agents ? (owner ? `/orgs/${owner}/agents` : "/user/agents") : null);
  // An owner that is not an Organization is a personal account: fall back to your own list filtered to it.
  const mine = useApiGet<{ agents: Agent[] }>(agents && owner && r.error ? "/user/agents" : null);
  if (!agents) return <NotFound agentOff />;
  const list = (r.data?.agents ?? mine.data?.agents.filter((a) => a.owner === owner) ?? []);
  r.loading ||= mine.loading;
  return (
    <div className="page">
      <h1 className="h1">Agents</h1>
      {r.loading ? <p className="sub" role="status">Loading…</p> : list.length === 0
        ? <EmptyState title="No Agents yet" hint="A User registers an Agent and becomes its Sponsor. Registered Agents appear here." />
        : <Box><table className="t"><tbody>{list.map((a) => (
          <tr key={a.id}><td><Link to={agentPath(a)}><Who k={a.slug} agent /></Link></td><td>sponsored by @{a.sponsor}</td><td>{a.client}</td><td>{a.paused ? "paused" : "active"}</td></tr>
        ))}</tbody></table></Box>}
    </div>
  );
}
