import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "./api";
import type { Interest } from "./eventStream";
import { useEvents, useStreamStatus } from "./useEvents";

/**
 * GET an /api/v1 path now, then keep it fresh while `live(data)` holds. With `interest` and a live Event stream the
 * path is refetched when a matching Event arrives (debounced 150 ms) and after a stream reset; otherwise (no interest,
 * stream paused or absent) it falls back to polling every `ms` (the browser revalidates with ETag, so unchanged
 * responses are cheap 304s). Returns the latest data; errors keep the previous data and set `error`.
 */
export function usePoll<T>(path: string | null, live: (d: T) => boolean, ms = 2000, interest?: Interest): { data?: T; error?: string } {
  const [s, setS] = useState<{ data?: T; error?: string }>({});
  const status = useStreamStatus();
  const streaming = interest !== undefined && status === "live";
  const fetchRef = useRef<() => void>(() => undefined);
  const liveRef = useRef(true);
  const debounce = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    if (path === null) return;
    let stop = false;
    let timer: ReturnType<typeof setTimeout>;
    const tick = async () => {
      let again = true;
      try {
        const data = await api<T>("GET", path);
        if (stop) return;
        setS({ data });
        again = live(data);
        liveRef.current = again;
      } catch (e) {
        if (stop) return;
        setS((p) => ({ ...p, error: e instanceof Error ? e.message : String(e) }));
      }
      if (again && !stop && !streaming) timer = setTimeout(tick, ms);
    };
    fetchRef.current = () => void tick();
    void tick();
    return () => { stop = true; clearTimeout(timer); clearTimeout(debounce.current); };
  }, [path, ms, streaming]); // eslint-disable-line react-hooks/exhaustive-deps
  const refetch = useCallback(() => { clearTimeout(debounce.current); debounce.current = setTimeout(() => fetchRef.current(), 150); }, []);
  useEvents(interest ?? null, refetch, refetch); // subscribing is what opens the stream; while polling, an Event just refetches sooner
  return s;
}
