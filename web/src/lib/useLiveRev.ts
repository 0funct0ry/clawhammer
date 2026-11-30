import { useEffect, useRef, useState } from "react";
import type { Interest } from "./eventStream";
import { useEvents } from "./useEvents";

/**
 * A counter that increments (debounced 200 ms) when a matching Event arrives or the stream resets. Put it in a data
 * path or a dependency list (`?n=${rev}`) to refetch live. `match` narrows further than the interest (for example one Issue number).
 * Without a live stream nothing arrives and the counter stays 0, so screens keep their normal loading behaviour.
 */
export function useLiveRev(interest: Interest | null, match?: (e: { type: string; data: Record<string, unknown> }) => boolean): number {
  const [rev, setRev] = useState(0);
  const t = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const bump = () => { clearTimeout(t.current); t.current = setTimeout(() => setRev((r) => r + 1), 200); };
  useEffect(() => () => clearTimeout(t.current), []);
  useEvents(interest, (e) => { if (!match || match(e)) bump(); }, bump);
  return rev;
}
