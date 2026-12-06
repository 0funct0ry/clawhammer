import { useShowAgents } from "../lib/agentFeatures";
import { isActive } from "../lib/leases";
import { useLeases } from "../lib/useLeases";
import { useNow } from "../lib/useNow";
import { LeaseChip } from "./LeaseChip";

/**
 * Lease chips for one thing in a Repository: the active Leases of `kind` whose target is one of `targets`
 * (`issue` numbers as strings, `branch` names). Renders nothing when agent features are off or nothing is leased,
 * and updates live with the Repository's `lease.*` Events.
 */
export function LeaseChips({ owner, repo, kind, targets }: { owner: string; repo: string; kind: "issue" | "branch"; targets: string[] }) {
  const [agents] = useShowAgents();
  const { leases } = useLeases(owner, repo);
  const now = useNow(5000);
  if (!agents) return null;
  const hit = leases.filter((l) => l.target_kind === kind && targets.includes(l.target) && isActive(l, now));
  if (hit.length === 0) return null;
  return <span className="inline-flex flex-wrap gap-1">{hit.map((l) => <LeaseChip key={l.id} lease={l} />)}</span>;
}
