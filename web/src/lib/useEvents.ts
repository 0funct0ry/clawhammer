import { useContext, useEffect, useRef } from "react";
import { StreamContext } from "../components/EventStreamProvider";
import type { Envelope, Interest, StreamStatus } from "./eventStream";

/** The stream's status (`live`, `connecting`, `paused`, `idle`). Outside a provider it is `paused`, so consumers poll. */
export const useStreamStatus = (): StreamStatus => useContext(StreamContext).status;

/**
 * Subscribe to Events by interest (`types` globs, optional `repo`). `onEvent` runs for each matching Event and
 * `onReset` whenever the data may have changed unseen (stream re-opened, `reset` frame): refetch there. The latest
 * callbacks are used without resubscribing; the subscription follows `types`/`repo`.
 */
export function useEvents(interest: Interest | null, onEvent: (e: Envelope) => void, onReset?: () => void) {
  const { client } = useContext(StreamContext);
  const cb = useRef({ onEvent, onReset });
  cb.current = { onEvent, onReset };
  const key = interest ? JSON.stringify([interest.types, interest.repo ?? null]) : "";
  useEffect(() => {
    if (!client || !interest) return;
    return client.subscribe(interest, { event: (e) => cb.current.onEvent(e), reset: () => cb.current.onReset?.() });
  }, [client, key]); // eslint-disable-line react-hooks/exhaustive-deps
}
