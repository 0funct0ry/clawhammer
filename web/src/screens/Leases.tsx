import { EmptyState } from "../components/EmptyState";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { NotFound } from "./NotFound";

/** Leases* (agent features only). Leases arrive in M21; until then an empty state, inside the Repository header when `owner`/`repo` are given. */
export function Leases({ owner, repo }: { owner?: string; repo?: string }) {
  const [agents] = useShowAgents();
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      {owner && repo ? <RepoHead owner={owner} repo={repo} tab="leases" /> : <h1 className="h1">Leases</h1>}
      <EmptyState title="No Leases held" hint="An Agent takes a Lease on an Issue, path or branch before it starts work. Active Leases appear here." />
    </div>
  );
}
