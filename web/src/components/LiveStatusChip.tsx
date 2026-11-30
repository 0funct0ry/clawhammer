import { useStreamStatus } from "../lib/useEvents";

/** Unobtrusive "Live updates paused" chip shown while the Event stream is down and screens fall back to polling. Renders nothing otherwise. */
export function LiveStatusChip() {
  const status = useStreamStatus();
  if (status !== "paused") return null;
  return <span role="status" title="Reconnecting to the live Event stream; this page refreshes by polling meanwhile" className="fixed bottom-3 right-3 z-40 rounded-full border border-border bg-card px-3 py-1 text-xs text-muted-foreground shadow">Live updates paused</span>;
}
