import { useEffect, useId, useState } from "react";
import { api } from "../lib/api";
import type { OrgMember } from "../lib/orgs";
import { Input } from "./Input";

/**
 * Username field with suggestions. Props: `value`, `onChange(text)`, `label` (accessible name),
 * optional `placeholder` and `exclude` (usernames to hide, for example current members).
 * While you type it asks GET /users?q= (after a short pause) and lists matching users by username
 * and display name. Arrow keys move, Enter or a click picks, Escape closes. A failed search shows
 * no list, so the field still works as plain text.
 */
export function UserPicker({ value, onChange, label, placeholder = "username", exclude = [] }: { value: string; onChange: (v: string) => void; label: string; placeholder?: string; exclude?: string[] }) {
  const id = useId();
  const [opts, setOpts] = useState<OrgMember[]>([]);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const [picked, setPicked] = useState("");
  useEffect(() => {
    const q = value.trim();
    if (q === "" || q === picked) { setOpts([]); return; }
    let live = true;
    const t = setTimeout(() => {
      api<{ users: OrgMember[] }>("GET", `/users?q=${encodeURIComponent(q)}`)
        .then((r) => { if (live) { setOpts(r.users.filter((u) => !exclude.includes(u.username))); setActive(0); } }, () => live && setOpts([]));
    }, 150);
    return () => { live = false; clearTimeout(t); };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value, picked, exclude.join(",")]);
  const show = open && opts.length > 0;
  const pick = (u: OrgMember) => { setPicked(u.username); onChange(u.username); setOpen(false); };
  const onKey = (e: React.KeyboardEvent) => {
    if (e.key === "Escape") setOpen(false);
    else if (!show) return;
    else if (e.key === "ArrowDown") { e.preventDefault(); setActive((a) => (a + 1) % opts.length); }
    else if (e.key === "ArrowUp") { e.preventDefault(); setActive((a) => (a - 1 + opts.length) % opts.length); }
    else if (e.key === "Enter") { e.preventDefault(); pick(opts[active]); }
  };
  return (
    <div className="combo">
      <Input role="combobox" aria-label={label} aria-expanded={show} aria-controls={`${id}-list`} aria-autocomplete="list"
        aria-activedescendant={show ? `${id}-${active}` : undefined} autoComplete="off" value={value} placeholder={placeholder}
        onChange={(e) => { setPicked(""); onChange(e.target.value); setOpen(true); }} onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 120)} onKeyDown={onKey} />
      {show && (
        <ul className="opts" id={`${id}-list`} role="listbox" aria-label={`${label} suggestions`}>
          {opts.map((u, i) => (
            <li key={u.id} id={`${id}-${i}`} role="option" aria-selected={i === active} onMouseDown={(e) => { e.preventDefault(); pick(u); }}>
              <b>{u.username}</b>{u.display_name && u.display_name !== u.username && <span className="hint">{u.display_name}</span>}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
