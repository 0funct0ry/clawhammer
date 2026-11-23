import { useId, useRef, useState, type ReactNode } from "react";
import { Button } from "./Button";
import { Input } from "./Input";
import { useDismiss } from "./useDismiss";
import { useFocusTrap } from "./useFocusTrap";

/**
 * Modal dialog (role="dialog", aria-modal) with focus trap, Esc and backdrop close. Never the native <dialog>.
 * Typed-name confirm variant: pass `confirmName` and the confirm button stays disabled until the user types it exactly
 * (for destructive actions such as deleting a Repository); then `onConfirm` runs. Without it, `footer` is rendered as given.
 */
export function Dialog({ open, title, description, onClose, children, footer, confirmName, confirmLabel = "Delete", onConfirm }: {
  open: boolean; title: string; description?: ReactNode; onClose: () => void; children?: ReactNode; footer?: ReactNode;
  confirmName?: string; confirmLabel?: string; onConfirm?: () => void;
}) {
  const box = useRef<HTMLDivElement>(null);
  const [typed, setTyped] = useState("");
  const tid = useId();
  const did = useId();
  useFocusTrap(box, open);
  useDismiss([box], open, onClose);
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-[60] grid place-items-center bg-black/45 p-4">
      <div ref={box} tabIndex={-1} role="dialog" aria-modal="true" aria-labelledby={tid} aria-describedby={description ? did : undefined}
        className="w-full max-w-md rounded-lg border border-border bg-popover p-5 text-popover-foreground shadow-lg outline-none">
        <h2 id={tid} className="text-base">{title}</h2>
        {description && <p id={did} className="mt-1 text-[13px] text-muted-foreground">{description}</p>}
        {children && <div className="mt-3">{children}</div>}
        {confirmName !== undefined && (
          <div className="mt-3 flex flex-col gap-1.5">
            <label htmlFor={`${tid}-c`} className="text-xs">Type <b className="font-mono">{confirmName}</b> to confirm</label>
            <Input id={`${tid}-c`} value={typed} onChange={(e) => setTyped(e.target.value)} autoComplete="off" />
          </div>
        )}
        <div className="mt-4 flex justify-end gap-2">
          {confirmName !== undefined ? (
            <>
              <Button variant="outline" onClick={onClose}>Cancel</Button>
              <Button variant="destructive" disabled={typed !== confirmName} onClick={() => onConfirm?.()}>{confirmLabel}</Button>
            </>
          ) : footer}
        </div>
      </div>
    </div>
  );
}
