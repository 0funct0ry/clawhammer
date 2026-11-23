import { useId, useRef, type ReactNode } from "react";
import { cn } from "./cn";
import { useDismiss } from "./useDismiss";
import { useFocusTrap } from "./useFocusTrap";
import { Icon } from "../../icons/Icon";

/** Side panel sliding in from the `side` edge (default right) with title, close button, focus trap, Esc and backdrop close. role="dialog" aria-modal. */
export function Sheet({ open, title, onClose, children, side = "right" }: { open: boolean; title: string; onClose: () => void; children?: ReactNode; side?: "left" | "right" }) {
  const box = useRef<HTMLDivElement>(null);
  const tid = useId();
  useFocusTrap(box, open);
  useDismiss([box], open, onClose);
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-[60] bg-black/45">
      <div ref={box} tabIndex={-1} role="dialog" aria-modal="true" aria-labelledby={tid}
        className={cn("absolute inset-y-0 flex w-full max-w-sm flex-col border-border bg-popover text-popover-foreground shadow-lg outline-none", side === "right" ? "right-0 border-l" : "left-0 border-r")}>
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h2 id={tid} className="text-base">{title}</h2>
          <button type="button" aria-label="Close" onClick={onClose} className="grid size-7 cursor-pointer place-items-center rounded-md text-muted-foreground hover:bg-accent"><Icon name="x" /></button>
        </div>
        <div className="flex-1 overflow-auto p-4">{children}</div>
      </div>
    </div>
  );
}
