import { createContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useUser } from "../lib/session";
import type { EventStreamClient, SourceLike, StreamStatus } from "../lib/eventStream";

export interface StreamContextValue { client: EventStreamClient | null; status: StreamStatus }
export const StreamContext = createContext<StreamContextValue>({ client: null, status: "paused" });

/**
 * Owns the tab's single EventSource (via EventStreamClient) and exposes it and its status through context.
 * `make` builds the source (defaults to the browser's EventSource; tests pass a fake). Wires the page-visibility
 * handling: the stream closes after 60 s hidden and resumes with replay. Without EventSource support the status stays `paused`.
 */
export function EventStreamProvider({ children, make }: { children: ReactNode; make?: (url: string) => SourceLike }) {
  const user = useUser();
  const [client, setClient] = useState<EventStreamClient | null>(null);
  const [status, setStatus] = useState<StreamStatus>("paused");
  // The client is loaded on demand (keeps the initial bundle small); until then screens poll.
  useEffect(() => {
    if (!user) { setClient(null); return; }
    const f = make ?? (typeof EventSource !== "undefined" ? (u: string) => new EventSource(u, { withCredentials: true }) as never : null);
    if (!f) return;
    let live = true;
    void import("../lib/eventStream").then(({ EventStreamClient: C }) => { if (live) setClient(new C(f)); });
    return () => { live = false; };
  }, [make, !!user]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!client) { setStatus("paused"); return; }
    setStatus(client.status);
    const off = client.onStatus(() => setStatus(client.status));
    const vis = () => client.visibility(document.hidden);
    document.addEventListener("visibilitychange", vis);
    return () => { off(); document.removeEventListener("visibilitychange", vis); client.destroy(); };
  }, [client]);
  const value = useMemo(() => ({ client, status }), [client, status]);
  return <StreamContext.Provider value={value}>{children}</StreamContext.Provider>;
}
