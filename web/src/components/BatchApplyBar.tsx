import { Button } from "./Button";

/** Bar shown over the diff while suggestions are queued: "N suggestions in batch" with Apply (one commit) and Clear. Renders nothing when the batch is empty. */
export function BatchApplyBar({ count, busy, onApply, onClear }: { count: number; busy?: boolean; onApply: () => void; onClear: () => void }) {
  if (count === 0) return null;
  return (
    <div className="row" role="region" aria-label="Suggestion batch" style={{ position: "sticky", top: 0, zIndex: 2, padding: "8px 12px", marginBottom: 10, border: "1px solid var(--border)", borderRadius: 8, background: "var(--card)" }}>
      <b>{count} suggestion{count === 1 ? "" : "s"} in batch</b>
      <span style={{ flex: 1 }} />
      <Button sm onClick={onClear}>Clear</Button>
      <Button sm variant="pri" disabled={busy} onClick={onApply}>Commit suggestions</Button>
    </div>
  );
}
