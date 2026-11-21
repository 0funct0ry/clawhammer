import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Kbd } from "./Kbd";

export interface MenuItem {
  id: string;
  label: ReactNode;
  onSelect: () => void;
  /** Group heading shown before the first item of each new group. */
  group?: string;
  /** Leading icon (any node, 15px). */
  icon?: ReactNode;
  /** Right-aligned key hint, only for shortcuts that really exist. */
  shortcut?: string;
  danger?: boolean;
  /** Draw a divider above this item. */
  divider?: boolean;
}

/**
 * Dropdown (never a native <select>). `trigger` is the visible button content and
 * `triggerClass` its class (e.g. the mockup's `.ws` or `.ib`). Items may carry an
 * icon, a shortcut hint, a divider and a danger style; `header` renders a static
 * block on top. The panel opens left-aligned and flips to right-aligned when it
 * would leave the viewport, so it is never clipped. Esc and outside clicks dismiss;
 * ArrowUp/ArrowDown move between items.
 */
export function Menu({ trigger, items, label, triggerClass = "btn", header }: { trigger: ReactNode; items: MenuItem[]; label: string; triggerClass?: string; header?: ReactNode }) {
  const [open, setOpen] = useState(false);
  const [alignRight, setAlignRight] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    if (!open || !panel.current) return;
    setAlignRight(false);
    const r = panel.current.getBoundingClientRect();
    if (r.right > window.innerWidth - 8) setAlignRight(true);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const click = (e: MouseEvent) => !ref.current?.contains(e.target as Node) && setOpen(false);
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        const els = [...(panel.current?.querySelectorAll<HTMLElement>("[role=menuitem]") ?? [])];
        const i = els.indexOf(document.activeElement as HTMLElement);
        els[(i + (e.key === "ArrowDown" ? 1 : -1) + els.length) % els.length]?.focus();
      }
    };
    document.addEventListener("mousedown", click);
    document.addEventListener("keydown", key);
    return () => { document.removeEventListener("mousedown", click); document.removeEventListener("keydown", key); };
  }, [open]);

  let group = "";
  return (
    <div ref={ref} style={{ position: "relative", display: "inline-flex" }}>
      <button type="button" className={triggerClass} aria-haspopup="menu" aria-expanded={open} aria-label={label} title={open ? undefined : label} onClick={() => setOpen(!open)}>{trigger}</button>
      {open && (
        <div ref={panel} className={`menu${alignRight ? " right" : ""}`} role="menu">
          {header && <div className="mhead">{header}</div>}
          {items.map((it) => {
            const hd = it.group && it.group !== group ? <div className="grp">{(group = it.group)}</div> : null;
            return (
              <div key={it.id}>
                {it.divider && <div className="sep" role="separator" />}
                {hd}
                <button role="menuitem" className={it.danger ? "danger" : ""} onClick={() => { setOpen(false); it.onSelect(); }}>
                  {it.icon && <span className="mi" aria-hidden="true">{it.icon}</span>}
                  <span className="ml">{it.label}</span>
                  {it.shortcut && <Kbd>{it.shortcut}</Kbd>}
                </button>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
