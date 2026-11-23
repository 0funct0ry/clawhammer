import { EmptyState } from "../components/EmptyState";
import { useShowAgents } from "../lib/agentFeatures";
import { NotFound } from "./NotFound";

/** Agent profile* (agent features only). Agents arrive in M20; until then every slug is unknown. */
export function AgentProfile({ slug }: { owner: string; slug: string }) {
  const [agents] = useShowAgents();
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      <h1 className="h1">{slug}</h1>
      <EmptyState title="No such Agent" hint="Agents are not registered on this instance yet." />
    </div>
  );
}
