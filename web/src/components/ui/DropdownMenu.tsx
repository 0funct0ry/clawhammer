import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { cn } from "./cn";
import { useDismiss } from "./useDismiss";

export type MenuEntry =
  | { type?: "item"; label: string; onSelect: () => void; shortcut?: string; checked?: boolean; destructive?: boolean; disabled?: boolean; icon?: ReactNode }
  | { type: "label"; label: string }
  | { type: "header"; content: ReactNode }
  | { type: "separator" };

/**
 * Dropdown menu (role="menu"). Items are data: actions, checked items (role="menuitemcheckbox"), group labels and separators.
 * Items may carry a leading `icon` and a plain right-aligned `shortcut` hint (only for shortcuts that exist). A `header` entry is a static
 * block (e.g. the account card). The check column is reserved only when some item is checkable, so other menus stay flush left.
 * Keyboard: ↓/↑ move (wrapping), Home/End, Enter/Space select, Esc closes and returns focus to the trigger.
 */
export function DropdownMenu({ trigger, label, items, align = "start", triggerClassName, menuClassName }: { trigger: ReactNode; label: string; items: MenuEntry[]; align?: "start" | "end"; triggerClassName?: string; menuClassName?: string }) {
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const id = useId();
  const hasChecks = items.some((it) => it.type !== "separator" && it.type !== "label" && it.type !== "header" && it.checked !== undefined);
  const close = (refocus = true) => { setOpen(false); if (refocus) btn.current?.focus(); };
  useDismiss([wrap], open, () => close());
  const enabled = () => [...(menu.current?.querySelectorAll<HTMLElement>('[role^="menuitem"]:not([aria-disabled="true"])') ?? [])];
  useEffect(() => { if (open) enabled()[0]?.focus(); }, [open]);
  const key = (e: React.KeyboardEvent) => {
    const els = enabled();
    const i = els.indexOf(document.activeElement as HTMLElement);
    const go = (n: number) => { e.preventDefault(); els[(n + els.length) % els.length]?.focus(); };
    if (e.key === "ArrowDown") go(i + 1);
    else if (e.key === "ArrowUp") go(i - 1);
    else if (e.key === "Home") go(0);
    else if (e.key === "End") go(els.length - 1);
    else if (e.key === "Tab") close(false);
  };
  return (
    <div ref={wrap} className="relative inline-block">
      <button ref={btn} type="button" aria-label={label} aria-haspopup="menu" aria-expanded={open} aria-controls={open ? id : undefined}
        onClick={() => setOpen((o) => !o)}
        onKeyDown={(e) => { if (e.key === "ArrowDown" && !open) { e.preventDefault(); setOpen(true); } }}
        className={cn("inline-flex cursor-pointer items-center gap-1.5", triggerClassName)}>{trigger}</button>
      {open && (
        <div ref={menu} id={id} role="menu" aria-label={label} onKeyDown={key} className={cn("absolute top-full z-50 mt-1 min-w-[220px] rounded-lg border border-border bg-popover p-1 text-[13px] text-popover-foreground shadow-lg", align === "end" ? "right-0" : "left-0", menuClassName)}>
          {items.map((it, n) => {
            if (it.type === "separator") return <div key={n} role="separator" className="my-1 h-px bg-border" />;
            if (it.type === "header") return <div key={n} className="px-2 pb-2.5 pt-2">{it.content}</div>;
            if (it.type === "label") return <div key={n} className="px-2 py-1 text-[11px] font-semibold uppercase tracking-wide text-subtle">{it.label}</div>;
            const checkable = it.checked !== undefined;
            return (
              <div key={n} role={checkable ? "menuitemcheckbox" : "menuitem"} aria-checked={checkable ? it.checked : undefined} aria-disabled={it.disabled || undefined} tabIndex={-1}
                onClick={() => { if (!it.disabled) { it.onSelect(); close(); } }}
                onKeyDown={(e) => { if ((e.key === "Enter" || e.key === " ") && !it.disabled) { e.preventDefault(); it.onSelect(); close(); } }}
                className={cn("flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 outline-none focus:bg-accent hover:bg-accent aria-disabled:cursor-default aria-disabled:opacity-50", it.destructive && "text-destructive")}>
                {hasChecks && <span className="w-4 flex-none text-primary">{it.checked ? "✓" : ""}</span>}
                {it.icon && <span aria-hidden="true" className="flex flex-none text-muted-foreground">{it.icon}</span>}
                <span className="flex-1 whitespace-nowrap">{it.label}</span>
                {it.shortcut && <span className="ml-auto pl-4 font-mono text-[11px] font-medium text-subtle">{it.shortcut}</span>}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
