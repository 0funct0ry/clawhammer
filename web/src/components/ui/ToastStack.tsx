import { useCallback, useEffect, useRef, useState } from "react";
import { subscribeToasts, type ToastMessage } from "../toastBus";
import { cn } from "./cn";
import { Icon } from "../../icons/Icon";

type Live = ToastMessage & { id: number };

/**
 * Toast stack: bottom-right, newest last, max 4, in an aria-live region. Auto-dismisses after `ttl` ms (errors 3×), with a close
 * button and an optional action. Mount once; raise toasts with `toast()` from components/toastBus.
 */
export function ToastStack({ ttl = 3500 }: { ttl?: number }) {
  const [items, setItems] = useState<Live[]>([]);
  const next = useRef(0);
  const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>());
  const close = useCallback((id: number) => { clearTimeout(timers.current.get(id)); timers.current.delete(id); setItems((xs) => xs.filter((x) => x.id !== id)); }, []);
  useEffect(() => subscribeToasts((m) => {
    const id = ++next.current;
    setItems((xs) => [...xs.slice(-3), { ...m, id }]);
    timers.current.set(id, setTimeout(() => close(id), m.kind === "error" ? ttl * 3 : ttl));
  }), [close, ttl]);
  useEffect(() => { const t = timers.current; return () => t.forEach(clearTimeout); }, []);
  const tone = { success: "border-success/40", error: "border-destructive/50", info: "border-border" } as const;
  return (
    <div aria-live="polite" className="fixed bottom-4 right-4 z-[70] flex w-80 max-w-[calc(100vw-2rem)] flex-col gap-2">
      {items.map((x) => (
        <div key={x.id} role={x.kind === "error" ? "alert" : "status"} className={cn("flex items-start gap-2.5 rounded-lg border bg-popover p-3 text-[13px] shadow-lg", tone[x.kind])}>
          <Icon name={x.kind === "error" ? "alert" : x.kind === "success" ? "check" : "info"} size={16} className={cn("mt-0.5 flex-none", x.kind === "error" ? "text-destructive" : x.kind === "success" ? "text-success" : "text-info")} />
          <div className="min-w-0 flex-1"><div className="font-semibold">{x.text}</div>{x.description && <div className="text-xs text-muted-foreground">{x.description}</div>}</div>
          {x.action && <button type="button" className="cursor-pointer rounded-md border border-input px-2 py-0.5 text-xs font-semibold hover:bg-accent" onClick={() => { x.action!.onClick(); close(x.id); }}>{x.action.label}</button>}
          <button type="button" aria-label="Dismiss" onClick={() => close(x.id)} className="cursor-pointer text-muted-foreground hover:text-foreground"><Icon name="x" size={14} /></button>
        </div>
      ))}
    </div>
  );
}
