import { cn } from "./cn";

/** Thin divider line. `orientation` horizontal (default) or vertical; role="separator" with aria-orientation. */
export function Separator({ orientation = "horizontal", className }: { orientation?: "horizontal" | "vertical"; className?: string }) {
  return <div role="separator" aria-orientation={orientation} className={cn("bg-border flex-none", orientation === "horizontal" ? "h-px w-full" : "w-px self-stretch", className)} />;
}
