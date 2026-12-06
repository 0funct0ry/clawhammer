import { REASON_TEXT, isActive, targetLabel, type Lease } from "../lib/leases";
import { ago } from "../lib/browse";
import { useNow } from "../lib/useNow";
import { Button } from "./Button";
import { LeaseChip } from "./LeaseChip";
import { Who } from "./Who";

/**
 * One row of the Repository Leases table: target, holder, purpose, live countdown (or why it ended) and, for an
 * active Lease when `onBreak` is given, a "Break" button.
 */
export function LeaseRow({ lease, onBreak }: { lease: Lease; onBreak?: (l: Lease) => void }) {
  const now = useNow(isActive(lease, Date.now()) ? 1000 : null);
  const active = isActive(lease, now);
  return (
    <tr>
      <td>{lease.target_kind}</td>
      <td><code>{targetLabel(lease)}</code></td>
      <td><Who k={lease.holder} agent /></td>
      <td>{lease.purpose || <span className="text-muted-foreground">—</span>}</td>
      <td>{active ? <LeaseChip lease={lease} /> : <span className="hint">{lease.released_reason ? REASON_TEXT[lease.released_reason] ?? lease.released_reason : "expired"} {ago(lease.released_at ?? lease.expires_at)}</span>}</td>
      <td>{active && onBreak && <Button sm onClick={() => onBreak(lease)}>Break</Button>}</td>
    </tr>
  );
}
