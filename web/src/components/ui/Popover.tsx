import { useId, useRef, useState, type ReactNode } from "react";
import { cn } from "./cn";
import { useDismiss } from "./useDismiss";

/**
 * Click-to-open floating panel anchored under a trigger button. `trigger` is the button's content, `label` its accessible name.
 * Closes on Esc and outside click, returning focus to the trigger. The panel is role="dialog" (non-modal).
 */
export function Popover({ trigger, label, children, align = "start", triggerClassName }: { trigger: ReactNode; label: string; children: ReactNode | ((close: () => void) => ReactNode); align?: "start" | "end"; triggerClassName?: string }) {
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const id = useId();
  const close = () => { setOpen(false); btn.current?.focus(); };
  useDismiss([wrap], open, close);
  return (
    <div ref={wrap} className="relative inline-block">
      <button ref={btn} type="button" aria-label={label} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? id : undefined} onClick={() => setOpen((o) => !o)}
        className={cn("inline-flex cursor-pointer items-center gap-1.5", triggerClassName)}>{trigger}</button>
      {open && (
        <div id={id} role="dialog" aria-label={label} className={cn("absolute top-full z-50 mt-1 min-w-48 rounded-lg border border-border bg-popover p-2 text-popover-foreground shadow-lg", align === "end" ? "right-0" : "left-0")}>
          {typeof children === "function" ? children(close) : children}
        </div>
      )}
    </div>
  );
}
