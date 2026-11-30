import { useEffect, useRef, useState } from "react";
import type { Interest } from "./eventStream";
import { useEvents } from "./useEvents";

const busy = () => {
  const a = document.activeElement as HTMLElement | null;
  return !!a && (a.tagName === "TEXTAREA" || a.tagName === "INPUT" || a.isContentEditable) || window.scrollY > 200;
};

/**
 * Live timelines: when a matching Event arrives, call `refresh` at once, unless the reader is composing (a text field is
 * focused) or has scrolled down, in which case it only sets `pending` so the page can show a "New activity" pill
 * (clicking it calls `apply`). A stream reset always sets `pending` or refreshes the same way.
 */
export function useLiveActivity(interest: Interest | null, refresh: () => void, match?: (e: { type: string; data: Record<string, unknown> }) => boolean) {
  const [pending, setPending] = useState(false);
  const r = useRef(refresh);
  r.current = refresh;
  const on = () => { if (busy()) setPending(true); else r.current(); };
  useEvents(interest, (e) => { if (!match || match(e)) on(); }, on);
  useEffect(() => { if (!pending) return; const off = () => { if (!busy()) { setPending(false); r.current(); } }; window.addEventListener("scroll", off, { passive: true }); return () => window.removeEventListener("scroll", off); }, [pending]);
  return { pending, apply: () => { setPending(false); r.current(); } };
}
