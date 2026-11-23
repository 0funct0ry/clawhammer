import { useEffect, useId, useRef, useState } from "react";
import { cn } from "./cn";
import { useDismiss } from "./useDismiss";

export type SelectOption = { value: string; label: string; disabled?: boolean };

/**
 * Custom select (never a native <select>): a button (aria-haspopup="listbox") opening a role="listbox" of role="option" rows.
 * ↓/↑ move, Home/End, Enter/Space choose, Esc closes. Controlled via `value`/`onChange`.
 */
export function Select({ options, value, onChange, label, placeholder = "Select…", className }: { options: SelectOption[]; value: string; onChange: (v: string) => void; label: string; placeholder?: string; className?: string }) {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const wrap = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const id = useId();
  const close = () => { setOpen(false); btn.current?.focus(); };
  useDismiss([wrap], open, close);
  useEffect(() => { if (open) setActive(Math.max(0, options.findIndex((o) => o.value === value))); }, [open]); // eslint-disable-line react-hooks/exhaustive-deps
  const choose = (o: SelectOption) => { if (o.disabled) return; onChange(o.value); close(); };
  const step = (d: number) => { let n = active; for (let k = 0; k < options.length; k++) { n = (n + d + options.length) % options.length; if (!options[n].disabled) break; } setActive(n); };
  const key = (e: React.KeyboardEvent) => {
    if (!open) { if (e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); setOpen(true); } return; }
    if (e.key === "ArrowDown") { e.preventDefault(); step(1); }
    else if (e.key === "ArrowUp") { e.preventDefault(); step(-1); }
    else if (e.key === "Home") { e.preventDefault(); setActive(0); }
    else if (e.key === "End") { e.preventDefault(); setActive(options.length - 1); }
    else if (e.key === "Enter" || e.key === " ") { e.preventDefault(); choose(options[active]); }
  };
  const cur = options.find((o) => o.value === value);
  return (
    <div ref={wrap} className="relative inline-block">
      <button ref={btn} type="button" role="combobox" aria-label={label} aria-haspopup="listbox" aria-expanded={open} aria-controls={open ? id : undefined} aria-activedescendant={open ? `${id}-${active}` : undefined}
        onClick={() => setOpen((o) => !o)} onKeyDown={key}
        className={cn("inline-flex h-8 min-w-36 cursor-pointer items-center justify-between gap-2 rounded-md border border-input bg-card px-2.5 text-[13px]", !cur && "text-subtle", className)}>
        <span>{cur?.label ?? placeholder}</span><span aria-hidden className="text-subtle">▾</span>
      </button>
      {open && (
        <ul id={id} role="listbox" aria-label={label} className="absolute left-0 top-full z-50 m-0 mt-1 max-h-60 list-none min-w-full overflow-auto rounded-lg border border-border bg-popover p-1 text-[13px] shadow-lg">
          {options.map((o, i) => (
            <li key={o.value} id={`${id}-${i}`} role="option" aria-selected={o.value === value} aria-disabled={o.disabled || undefined}
              onMouseEnter={() => setActive(i)} onClick={() => choose(o)}
              className={cn("flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5", i === active && "bg-accent", o.disabled && "cursor-default opacity-50")}>
              <span className="w-4 text-primary">{o.value === value ? "✓" : ""}</span>{o.label}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
