import { useEffect, useRef, type ReactNode } from "react";

/**
 * Modal overlay (mockup `.ov` + `.sheet`), never the native <dialog>.
 * Closes on Esc and on backdrop click; focus moves into the sheet while open.
 */
export function Dialog({ open, title, onClose, children, footer }: { open: boolean; title: string; onClose: () => void; children: ReactNode; footer?: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    ref.current?.focus();
    const on = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, [open, onClose]);
  if (!open) return null;
  return (
    <div className="ov on" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div ref={ref} tabIndex={-1} role="dialog" aria-modal="true" aria-label={title} className="sheet" style={{ outline: "none" }}>
        <h3>{title}</h3>
        {children}
        {footer && <div className="row" style={{ justifyContent: "flex-end", marginTop: 14 }}>{footer}</div>}
      </div>
    </div>
  );
}
