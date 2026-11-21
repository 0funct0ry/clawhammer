import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Gauge } from "../components/Gauge";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { mmss, useLeaseClock } from "../lib/leaseClock";
import { RepoHead } from "../parts/RepoHead";
import { LEASES } from "../mock/data";
import { NotFound } from "./NotFound";

/** Repository Leases (mockup `V.leases`): live countdowns with draining bronze bars, Break buttons and the overlap explanation. Absent when agent features are off. */
export function Leases({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  const left = useLeaseClock();
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="leases" />
      <p className="sub" style={{ marginTop: -6 }}>Time-bounded locks that stop humans and Agents from colliding. Updates live.</p>
      <Box style={{ marginTop: 12 }}><table className="t">
        <thead><tr><th>Target</th><th>Holder</th><th>Purpose</th><th style={{ width: 220 }}>Expires</th><th /></tr></thead>
        <tbody>{LEASES.map((l, i) => (
          <tr key={l.t}><td><Chip>{l.k}</Chip> <code>{l.t}</code></td><td><Who k={l.h} /></td><td>{l.p}</td>
            <td><span>{mmss(left[i])}</span><Gauge value={left[i]} max={l.ttl} color="var(--bronze)" /></td>
            <td><Button sm onClick={() => toast(`Lease on ${l.t} broken`)}>Break</Button></td></tr>
        ))}</tbody>
      </table></Box>
      <div className="banner" style={{ marginTop: 14 }}>Path Leases use a conservative overlap test: <code>internal/retry/**</code> also blocks <code>internal/**</code> claims. Users get a warning on conflicting pushes; Agents are refused with <code>lease.conflict</code>.</div>
    </div>
  );
}
