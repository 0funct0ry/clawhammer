import { useCallback, useEffect, useRef, useState } from "react";
import { ToastItem } from "./ToastItem";
import { subscribeToasts, type ToastMessage } from "./toastBus";

interface Live extends ToastMessage { id: number }

/**
 * Toast host: stacks messages at the bottom right of the screen, newest at the bottom (at most 4).
 * Each one has a title, optional description and action, and a close button and dismisses itself after `ttl` ms (errors stay
 * three times as long). Mount once, raise toasts through `toast()`.
 */
export function Toast({ ttl = 3500 }: { ttl?: number }) {
  const [items, setItems] = useState<Live[]>([]);
  const next = useRef(0);
  const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>());
  const close = useCallback((id: number) => {
    clearTimeout(timers.current.get(id));
    timers.current.delete(id);
    setItems((xs) => xs.filter((x) => x.id !== id));
  }, []);
  useEffect(() => subscribeToasts((m) => {
    const id = ++next.current;
    setItems((xs) => [...xs.slice(-3), { ...m, id }]);
    timers.current.set(id, setTimeout(() => close(id), m.kind === "error" ? ttl * 3 : ttl));
  }), [close, ttl]);
  useEffect(() => { const t = timers.current; return () => t.forEach(clearTimeout); }, []);
  return (
    <div className="toasts" aria-live="polite">
      {items.map((x) => <ToastItem key={x.id} text={x.text} kind={x.kind} description={x.description} action={x.action} onClose={() => close(x.id)} />)}
    </div>
  );
}
