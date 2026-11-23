import { cn } from "./cn";

/** On/off toggle (role="switch", aria-checked). Space/Enter toggle it. Controlled: pass `checked` and `onChange`. */
export function Switch({ checked, onChange, label, disabled }: { checked: boolean; onChange: (v: boolean) => void; label: string; disabled?: boolean }) {
  return (
    <button type="button" role="switch" aria-checked={checked} aria-label={label} disabled={disabled} onClick={() => onChange(!checked)}
      className={cn("relative inline-flex h-5 w-9 flex-none cursor-pointer items-center rounded-full transition-colors disabled:opacity-50", checked ? "bg-primary" : "bg-input")}>
      <span className={cn("absolute left-0.5 size-4 rounded-full bg-white shadow-sm transition-transform motion-reduce:transition-none", checked && "translate-x-4")} />
    </button>
  );
}
