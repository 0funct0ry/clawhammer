import { formatLeft, msLeft, targetLabel, type Lease } from "../lib/leases";
import { useNow } from "../lib/useNow";
import { Chip } from "./Chip";

/**
 * Violet chip "leased by @scout, 18 m left" with a live countdown (it ticks every second and shows "expired" at zero).
 * `showTarget` prefixes what is leased (`#42`, a branch or a glob), for lists where the target is not obvious.
 */
export function LeaseChip({ lease, showTarget }: { lease: Lease; showTarget?: boolean }) {
  const now = useNow(1000);
  const left = msLeft(lease, now);
  return (
    <Chip tone={left > 0 ? "violet" : "ghost"} title={lease.purpose ? `${targetLabel(lease)}: ${lease.purpose}` : targetLabel(lease)}>
      {showTarget && <code>{targetLabel(lease)}</code>} leased by @{lease.holder}, {formatLeft(left)}
    </Chip>
  );
}
