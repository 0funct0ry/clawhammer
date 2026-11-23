import { useId, useMemo, useRef, useState } from "react";
import { cn } from "./cn";
import { useDismiss } from "./useDismiss";
import type { SelectOption } from "./Select";

/**
 * Searchable select: a text input (role="combobox") filtering a role="listbox" popover. Typing opens it, ↓/↑ move,
 * Enter picks, Esc closes. Controlled via `value`/`onChange`; shows `emptyText` when nothing matches.
 */
export function Combobox({ options, value, onChange, label, placeholder = "Search…", emptyText = "No matches" }: { options: SelectOption[]; value: string; onChange: (v: string) => void; label: string; placeholder?: string; emptyText?: string }) {
  const cur = options.find((o) => o.value === value);
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const wrap = useRef<HTMLDivElement>(null);
  const id = useId();
  useDismiss([wrap], open, () => setOpen(false));
  const shown = useMemo(() => options.filter((o) => o.label.toLowerCase().includes(q.toLowerCase())), [options, q]);
  const pick = (o?: SelectOption) => { if (!o || o.disabled) return; onChange(o.value); setQ(""); setOpen(false); };
  return (
    <div ref={wrap} className="relative inline-block">
      <input role="combobox" aria-label={label} aria-expanded={open} aria-autocomplete="list" aria-controls={open ? id : undefined} aria-activedescendant={open && shown[active] ? `${id}-${active}` : undefined}
        value={open ? q : cur?.label ?? ""} placeholder={placeholder} autoComplete="off"
        onFocus={() => setOpen(true)} onChange={(e) => { setQ(e.target.value); setActive(0); setOpen(true); }}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown") { e.preventDefault(); setOpen(true); setActive((a) => Math.min(a + 1, shown.length - 1)); }
          else if (e.key === "ArrowUp") { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
          else if (e.key === "Enter" && open) { e.preventDefault(); pick(shown[active]); }
        }}
        className="h-8 w-56 rounded-md border border-input bg-card px-2.5 text-[13px] placeholder:text-subtle" />
      {open && (
        <ul id={id} role="listbox" aria-label={label} className="absolute left-0 top-full z-50 m-0 mt-1 max-h-60 list-none w-full overflow-auto rounded-lg border border-border bg-popover p-1 text-[13px] shadow-lg">
          {shown.map((o, i) => (
            <li key={o.value} id={`${id}-${i}`} role="option" aria-selected={o.value === value} onMouseEnter={() => setActive(i)} onMouseDown={(e) => e.preventDefault()} onClick={() => pick(o)}
              className={cn("cursor-pointer rounded-md px-2 py-1.5", i === active && "bg-accent")}>{o.label}</li>
          ))}
          {shown.length === 0 && <li role="presentation" className="px-2 py-1.5 text-muted-foreground">{emptyText}</li>}
        </ul>
      )}
    </div>
  );
}
