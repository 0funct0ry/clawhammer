import { useState } from "react";
import { BreakLeaseDialog } from "../components/BreakLeaseDialog";
import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { LeaseRow } from "../components/LeaseRow";
import { useShowAgents } from "../lib/agentFeatures";
import { useUser } from "../lib/session";
import { useLeases } from "../lib/useLeases";
import type { Lease } from "../lib/leases";
import { RepoHead } from "../parts/RepoHead";
import { NotFound } from "./NotFound";

/**
 * Repository Leases page (agent features only): a live table of active Leases with holder, purpose and countdown,
 * refreshed by `lease.*` Events; "Show history" adds released and expired ones. Signed-in Users get a Break button
 * that opens a confirmation (admins and Sponsors only, enforced by the server).
 */
export function Leases({ owner, repo }: { owner?: string; repo?: string }) {
  const [agents] = useShowAgents();
  const user = useUser();
  const [all, setAll] = useState(false);
  const [breaking, setBreaking] = useState<Lease | null>(null);
  const { leases, loading, reload } = useLeases(owner ?? "", repo ?? "", all);
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      {owner && repo ? <RepoHead owner={owner} repo={repo} tab="leases" /> : <h1 className="h1">Leases</h1>}
      {owner && repo && (
        <>
          <label className="hint"><input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} /> Show history</label>
          {loading ? <p className="sub" role="status">Loading…</p> : leases.length === 0
            ? <EmptyState title="No Leases held" hint="An Agent takes a Lease on an Issue, path or branch before it starts work. Active Leases appear here." />
            : <Box><table className="t"><thead><tr><th>Kind</th><th>Target</th><th>Holder</th><th>Purpose</th><th>Status</th><th /></tr></thead>
              <tbody>{leases.map((l) => <LeaseRow key={l.id} lease={l} onBreak={user ? setBreaking : undefined} />)}</tbody></table></Box>}
          <BreakLeaseDialog owner={owner} repo={repo} lease={breaking} onClose={() => setBreaking(null)} onBroken={reload} />
        </>
      )}
      {!(owner && repo) && <EmptyState title="No Leases held" hint="Open a Repository to see its Leases; an Agent takes a Lease on an Issue, path or branch before it starts work." />}
    </div>
  );
}
