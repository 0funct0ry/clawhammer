import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Kbd } from "./Kbd";
import { useDismiss } from "./useDismiss";
import { cn } from "./cn";

export type PaletteCommand = { id: string; group: string; label: string; hint?: string; run: () => void };

/**
 * ⌘K command palette: modal with a search input (role="combobox") and grouped role="listbox" results. Substring filter,
 * ↑/↓ move, Enter runs, Esc or backdrop click closes. Commands are given in group order.
 */
export function CommandPalette({ open, commands, onClose, placeholder = "Type a command, a Repository, an Issue number…" }: { open: boolean; commands: PaletteCommand[]; onClose: () => void; placeholder?: string }) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const input = useRef<HTMLInputElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const id = useId();
  useDismiss([box], open, onClose);
  useEffect(() => { if (open) { setQ(""); setSel(0); input.current?.focus(); } }, [open]);
  const shown = useMemo(() => commands.filter((c) => c.label.toLowerCase().includes(q.toLowerCase())), [commands, q]);
  if (!open) return null;
  const run = (c?: PaletteCommand) => { if (!c) return; onClose(); c.run(); };
  let group = "";
  return (
    <div className="fixed inset-0 z-[80] grid items-start justify-items-center bg-black/45 px-4 pt-[12vh]">
      <div ref={box} role="dialog" aria-modal="true" aria-label="Command palette" className="w-full max-w-xl overflow-hidden rounded-lg border border-border bg-popover shadow-lg">
        <input ref={input} role="combobox" aria-expanded aria-controls={id} aria-activedescendant={shown[sel] ? `${id}-${sel}` : undefined} aria-label="Command" autoComplete="off"
          value={q} placeholder={placeholder} onChange={(e) => { setQ(e.target.value); setSel(0); }}
          onKeyDown={(e) => {
            if (e.key === "ArrowDown") { e.preventDefault(); setSel((s) => Math.min(s + 1, shown.length - 1)); }
            else if (e.key === "ArrowUp") { e.preventDefault(); setSel((s) => Math.max(s - 1, 0)); }
            else if (e.key === "Enter") run(shown[sel]);
          }}
          className="h-12 w-full border-b border-border bg-transparent px-4 text-sm outline-none placeholder:text-subtle" />
        <div id={id} role="listbox" aria-label="Results" className="max-h-80 overflow-auto p-1.5">
          {shown.map((c, i) => {
            const head = c.group !== group ? <div role="presentation" className="px-2 pb-1 pt-2 text-[11px] font-semibold uppercase tracking-wide text-subtle">{(group = c.group)}</div> : null;
            return (
              <div key={c.id}>
                {head}
                <div id={`${id}-${i}`} role="option" aria-selected={i === sel} onMouseEnter={() => setSel(i)} onClick={() => run(c)}
                  className={cn("flex cursor-pointer items-center justify-between rounded-md px-2 py-1.5 text-[13px]", i === sel && "bg-accent")}>
                  {c.label}{c.hint && <Kbd>{c.hint}</Kbd>}
                </div>
              </div>
            );
          })}
          {shown.length === 0 && <div className="px-3 py-6 text-center text-[13px] text-muted-foreground">No matches. Try a Repository, an Issue number or a command.</div>}
        </div>
      </div>
    </div>
  );
}
