import type { ReactNode } from "react";
import { cn } from "./cn";

/** Selectable card (e.g. Visibility: Public/Private). A native radio inside a label, so it works inside a form and by keyboard. Group several with the same `name`. */
export function RadioCard({ name, value, checked, onChange, title, description, icon }: { name: string; value: string; checked: boolean; onChange: (v: string) => void; title: string; description?: string; icon?: ReactNode }) {
  return (
    <label className={cn("flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors focus-within:outline-2 focus-within:outline-ring", checked ? "border-primary bg-primary-soft" : "border-border bg-card hover:bg-accent")}>
      <input type="radio" name={name} value={value} checked={checked} onChange={() => onChange(value)} className="mt-0.5 size-4 accent-primary" />
      {icon}
      <span>
        <span className="block font-semibold">{title}</span>
        {description && <span className="block text-xs text-muted-foreground">{description}</span>}
      </span>
    </label>
  );
}
