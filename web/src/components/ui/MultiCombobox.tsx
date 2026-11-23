import { useId, useMemo, useState, type ReactNode } from "react";
import { cn } from "./cn";

export type MultiOption = { value: string; label: string; node?: ReactNode };

/**
 * Searchable list of toggleable options (role="listbox", aria-multiselectable; or single-choice with `single`).
 * Meant to sit inside a Popover: a filter box on top, rows below with a check mark for chosen ones. Clicking or pressing Enter/Space on a row
 * toggles it and reports the whole new selection through `onChange` (in `single` mode, picking replaces the selection and picking the chosen one clears it).
 * ↓/↑ move between rows. `node` lets a row show richer content (avatar, label chip) than its plain `label`, which is what filtering searches.
 */
export function MultiCombobox({ options, selected, onChange, label, single = false, emptyText = "No matches" }: { options: MultiOption[]; selected: string[]; onChange: (next: string[]) => void; label: string; single?: boolean; emptyText?: string }) {
  const [q, setQ] = useState("");
  const [active, setActive] = useState(0);
  const id = useId();
  const shown = useMemo(() => options.filter((o) => o.label.toLowerCase().includes(q.toLowerCase())), [options, q]);
  const toggle = (o?: MultiOption) => {
    if (!o) return;
    const on = selected.includes(o.value);
    onChange(single ? (on ? [] : [o.value]) : on ? selected.filter((v) => v !== o.value) : [...selected, o.value]);
  };
  return (
    <div className="grid w-64 gap-1.5">
      <input aria-label={`Filter ${label}`} role="searchbox" autoFocus autoComplete="off" placeholder="Filter…" value={q}
        onChange={(e) => { setQ(e.target.value); setActive(0); }}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown") { e.preventDefault(); setActive((a) => Math.min(a + 1, shown.length - 1)); }
          else if (e.key === "ArrowUp") { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
          else if (e.key === "Enter") { e.preventDefault(); toggle(shown[active]); }
        }}
        className="h-8 rounded-md border border-input bg-card px-2.5 text-[13px] placeholder:text-subtle" />
      <ul role="listbox" aria-label={label} aria-multiselectable={!single || undefined} className="m-0 max-h-56 list-none overflow-auto p-0">
        {shown.map((o, i) => (
          <li key={o.value} id={`${id}-${i}`} role="option" aria-selected={selected.includes(o.value)} onClick={() => toggle(o)} onMouseEnter={() => setActive(i)}
            className={cn("flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-[13px]", i === active && "bg-accent")}>
            <span aria-hidden className="w-4 flex-none text-primary">{selected.includes(o.value) ? "✓" : ""}</span>{o.node ?? o.label}
          </li>
        ))}
        {shown.length === 0 && <li className="px-2 py-2 text-xs text-muted-foreground">{emptyText}</li>}
      </ul>
    </div>
  );
}
