import { useEffect, useState } from "react";

/** The current time in ms, refreshed every `everyMs` (default 1 s) so countdowns tick. Pass `null` to stop ticking. */
export function useNow(everyMs: number | null = 1000): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (everyMs === null) return;
    setNow(Date.now());
    const t = setInterval(() => setNow(Date.now()), everyMs);
    return () => clearInterval(t);
  }, [everyMs]);
  return now;
}
