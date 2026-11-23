import { useId } from "react";

export type RadioOption = { value: string; label: string; disabled?: boolean };

/** Vertical or horizontal radio set (role="radiogroup", native radios, so arrows move the selection). Controlled via `value`/`onChange`. */
export function RadioGroup({ options, value, onChange, label, inline }: { options: RadioOption[]; value: string; onChange: (v: string) => void; label: string; inline?: boolean }) {
  const name = useId();
  return (
    <div role="radiogroup" aria-label={label} className={inline ? "flex flex-wrap gap-4" : "flex flex-col gap-2"}>
      {options.map((o) => (
        <label key={o.value} className="inline-flex cursor-pointer items-center gap-2 text-[13px]">
          <input type="radio" name={name} value={o.value} checked={value === o.value} disabled={o.disabled} onChange={() => onChange(o.value)} className="size-4 accent-primary" />
          {o.label}
        </label>
      ))}
    </div>
  );
}
