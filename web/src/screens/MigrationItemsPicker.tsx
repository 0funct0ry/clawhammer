import { ITEM_CHOICES } from "../lib/migrations";

/** Checkbox group choosing which kinds of data to import besides the Git history; `value` is the list of selected item ids. */
export function MigrationItemsPicker({ value, onChange, disabled = [] }: { value: string[]; onChange: (v: string[]) => void; disabled?: string[] }) {
  const toggle = (id: string) => onChange(value.includes(id) ? value.filter((x) => x !== id) : [...value, id]);
  return (
    <fieldset className="field" style={{ border: 0, padding: 0 }}>
      <legend>Also import</legend>
      {ITEM_CHOICES.map((i) => (
        <label key={i.id} className="row min-h-6"><input type="checkbox" checked={value.includes(i.id)} disabled={disabled.includes(i.id)} onChange={() => toggle(i.id)} /> {i.label}</label>
      ))}
    </fieldset>
  );
}
