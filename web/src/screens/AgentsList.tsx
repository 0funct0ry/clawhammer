import { EmptyState } from "../components/EmptyState";
import { useShowAgents } from "../lib/agentFeatures";
import { NotFound } from "./NotFound";

/** Agents* (agent features only). Agents arrive in M20; until then an empty state. */
export function AgentsList() {
  const [agents] = useShowAgents();
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      <h1 className="h1">Agents</h1>
      <EmptyState title="No Agents yet" hint="A User registers an Agent and becomes its Sponsor. Registered Agents appear here." />
    </div>
  );
}
