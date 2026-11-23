import { Select } from "../ui/Select";

/**
 * Branch/tag picker used on Compare: a labelled custom Select ("base: main"). `names` are the refs to offer; the
 * current `value` is always offered even when it is not in the list (a typed range such as a commit SHA).
 */
export function RefSelect({ label, value, names, onChange }: { label: string; value: string; names: string[]; onChange: (v: string) => void }) {
  const list = value && !names.includes(value) ? [value, ...names] : names;
  return <Select label={label} value={value} onChange={onChange} placeholder={`${label}…`} className="min-w-44" options={list.map((n) => ({ value: n, label: `${label}: ${n}` }))} />;
}
