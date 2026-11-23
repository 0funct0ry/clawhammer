import { useRef } from "react";
import { cn } from "./cn";

/** Segmented control (role="radiogroup" of role="radio" buttons) with ←/→ roving selection. Controlled via `value`/`onChange`. */
export function Segmented({ options, value, onChange, label }: { options: { value: string; label: string }[]; value: string; onChange: (v: string) => void; label: string }) {
  const refs = useRef<(HTMLButtonElement | null)[]>([]);
  const move = (i: number, d: number) => {
    const n = (i + d + options.length) % options.length;
    onChange(options[n].value);
    refs.current[n]?.focus();
  };
  return (
    <div role="radiogroup" aria-label={label} className="inline-flex rounded-md bg-muted p-0.5">
      {options.map((o, i) => (
        <button key={o.value} ref={(el) => { refs.current[i] = el; }} type="button" role="radio" aria-checked={value === o.value} tabIndex={value === o.value ? 0 : -1}
          onClick={() => onChange(o.value)}
          onKeyDown={(e) => { if (e.key === "ArrowRight") { e.preventDefault(); move(i, 1); } else if (e.key === "ArrowLeft") { e.preventDefault(); move(i, -1); } }}
          className={cn("cursor-pointer rounded px-3 py-1 text-xs font-semibold", value === o.value ? "bg-card text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground")}>
          {o.label}
        </button>
      ))}
    </div>
  );
}
