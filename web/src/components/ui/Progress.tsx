import { cn } from "./cn";

/** Progress bar, role="progressbar" with aria-valuenow. `value` 0–100 (clamped); `tone` picks the fill colour. */
export function Progress({ value, tone = "primary", label, className }: { value: number; tone?: "primary" | "success" | "warning" | "destructive" | "agent"; label?: string; className?: string }) {
  const v = Math.max(0, Math.min(100, value));
  const fill = { primary: "bg-primary", success: "bg-success", warning: "bg-warning", destructive: "bg-destructive", agent: "bg-agent" }[tone];
  return (
    <div role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={v} aria-label={label} className={cn("h-1.5 w-full overflow-hidden rounded-full bg-muted", className)}>
      <div className={cn("h-full rounded-full transition-[width]", fill)} style={{ width: `${v}%` }} />
    </div>
  );
}
