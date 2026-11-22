import { ROLES, type Role } from "../lib/orgs";

/** Segmented picker for a Repository role (read, write, admin). Props: `value`, `onChange`, optional `label` for assistive tech. Built from buttons, not a native select. */
export function RolePicker({ value, onChange, label = "Role" }: { value: Role; onChange: (r: Role) => void; label?: string }) {
  return (
    <div className="tier" role="radiogroup" aria-label={label}>
      {ROLES.map((r) => <button key={r} type="button" role="radio" aria-checked={value === r} className={value === r ? "on" : ""} onClick={() => onChange(r)}>{r}</button>)}
    </div>
  );
}
