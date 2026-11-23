import { useId, type InputHTMLAttributes, type ReactNode } from "react";

/** Checkbox with an optional text label (real <input type=checkbox>, so keyboard and form behaviour are native). */
export function Checkbox({ label, id, ...rest }: Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & { label?: ReactNode }) {
  const gen = useId();
  const cid = id ?? gen;
  return (
    <span className="inline-flex items-center gap-2">
      <input id={cid} type="checkbox" className="size-4 cursor-pointer rounded-sm border-input accent-primary" {...rest} />
      {label && <label htmlFor={cid} className="cursor-pointer text-[13px]">{label}</label>}
    </span>
  );
}
