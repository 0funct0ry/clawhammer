import { useEffect, useState } from "react";
import { api } from "./api";

/**
 * GET an /api/v1 path now and every `ms` while `live(data)` holds (the browser revalidates with ETag, so unchanged
 * responses are cheap 304s). Returns the latest data; errors keep the previous data and set `error`.
 */
export function usePoll<T>(path: string | null, live: (d: T) => boolean, ms = 2000): { data?: T; error?: string } {
  const [s, setS] = useState<{ data?: T; error?: string }>({});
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
      } catch (e) {
        if (stop) return;
        setS((p) => ({ ...p, error: e instanceof Error ? e.message : String(e) }));
      }
      if (again && !stop) timer = setTimeout(tick, ms);
    };
    void tick();
    return () => { stop = true; clearTimeout(timer); };
  }, [path, ms]); // eslint-disable-line react-hooks/exhaustive-deps
  return s;
}
