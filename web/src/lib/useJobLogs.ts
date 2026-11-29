import { useEffect, useState } from "react";
import { api } from "./api";
import type { LogEntry } from "./logRows";

interface Page { lines: LogEntry[]; next: number; complete: boolean }

/**
 * Loads a Job attempt's log. Finished Jobs page through the JSON API; running ones tail the SSE stream
 * (the browser reconnects with Last-Event-ID, so a dropped connection resumes without gaps or duplicates).
 * An `attempt` event (infrastructure retry) clears the lines.
 */
export function useJobLogs(jobId: string, attempt: number, running: boolean): { lines: LogEntry[]; loading: boolean } {
  const [lines, setLines] = useState<LogEntry[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    let stop = false;
    let es: EventSource | undefined;
    setLines([]);
    setLoading(true);
    const q = `attempt=${attempt}`;
    if (!running) {
      (async () => {
        let after = 0;
        for (;;) {
          const p = await api<Page>("GET", `/jobs/${jobId}/logs?${q}&after=${after}&limit=1000`);
          if (stop) return;
          if (!p.lines.length) break;
          after = p.next;
          setLines((prev) => prev.concat(p.lines));
          if (p.complete) break;
        }
        setLoading(false);
      })().catch(() => !stop && setLoading(false));
    } else {
      es = new EventSource(`/api/v1/jobs/${jobId}/logs?${q}&follow=1`);
      es.addEventListener("line", (e) => {
        const l = JSON.parse((e as MessageEvent).data) as LogEntry;
        setLines((prev) => (prev.length && prev[prev.length - 1].n >= l.n ? prev : prev.concat(l)));
        setLoading(false);
      });
      es.addEventListener("attempt", () => setLines([]));
      es.addEventListener("end", () => { setLoading(false); es?.close(); });
      es.onerror = () => setLoading(false);
    }
    return () => { stop = true; es?.close(); };
  }, [jobId, attempt, running]);
  return { lines, loading };
}
