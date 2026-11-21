import { useEffect, useState } from "react";
import { subscribeToasts } from "./toastBus";

/** Mockup `.toast`: one message at the bottom centre, raised through `toast()`; fades out after `ttl` ms. Mount once. */
export function Toast({ ttl = 2200 }: { ttl?: number }) {
  const [msg, setMsg] = useState<{ text: string; id: number } | null>(null);
  useEffect(() => subscribeToasts((text) => setMsg({ text, id: Date.now() + Math.random() })), []);
  useEffect(() => {
    if (!msg) return;
    const t = setTimeout(() => setMsg(null), ttl);
    return () => clearTimeout(t);
  }, [msg, ttl]);
  return <div className={`toast${msg ? " on" : ""}`} role="status" aria-live="polite">{msg?.text}</div>;
}
