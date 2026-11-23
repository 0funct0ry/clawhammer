import { useEffect, useMemo, useRef, useState } from "react";
import { Kbd } from "./Kbd";

export interface Command { id: string; group: string; label: string; hint?: string; run: () => void; /** Always shown (not filtered by the typed text), e.g. server-side search results. */ always?: boolean }

/**
 * ⌘K palette (mockup `.pal`): grouped results (Go, Jump, Action), substring
 * filter, ↑/↓ to move, Enter to run, Esc or backdrop click to close.
 */
export function CommandPalette({ open, commands, onClose, placeholder = "Type a command, a Repository, an Issue number…", onQuery }: { open: boolean; commands: Command[]; onClose: () => void; placeholder?: string; onQuery?: (q: string) => void }) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => { onQuery?.(q); }, [q]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { if (open) { setQ(""); setSel(0); setTimeout(() => input.current?.focus(), 0); } }, [open]);
  const shown = useMemo(() => commands.filter((c) => c.always || c.label.toLowerCase().includes(q.toLowerCase())), [commands, q]);
  if (!open) return null;
  const run = (c?: Command) => { onClose(); c?.run(); };
  const key = (e: React.KeyboardEvent) => {
    if (e.key === "Escape") onClose();
    else if (e.key === "ArrowDown") { e.preventDefault(); setSel((s) => Math.min(s + 1, shown.length - 1)); }
    else if (e.key === "ArrowUp") { e.preventDefault(); setSel((s) => Math.max(s - 1, 0)); }
    else if (e.key === "Enter") run(shown[sel]);
  };
  let group = "";
  return (
    <div className="ov on" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="pal" role="dialog" aria-label="Command palette">
        <input ref={input} value={q} onChange={(e) => { setQ(e.target.value); setSel(0); }} onKeyDown={key} placeholder={placeholder} aria-label="Command" autoComplete="off" />
        <div className="res" role="listbox">
          {shown.map((c, i) => {
            const hd = c.group !== group ? <div className="grp">{(group = c.group)}</div> : null;
            return (
              <div key={c.id}>
                {hd}
                <div role="option" aria-selected={i === sel} className={`it${i === sel ? " on" : ""}`} onMouseEnter={() => setSel(i)} onClick={() => run(c)}>
                  {c.label}<span className="g">{c.hint && <Kbd>{c.hint}</Kbd>}</span>
                </div>
              </div>
            );
          })}
          {shown.length === 0 && <div className="empty">No matches. Try a Repository, an Issue number or a command.</div>}
        </div>
      </div>
    </div>
  );
}
