import type { HTMLAttributes } from "react";
import { cn } from "./cn";

/** Keyboard key cap, e.g. `<Kbd>⌘ K</Kbd>`. Renders a real <kbd>. */
export function Kbd({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return <kbd className={cn("inline-flex items-center rounded-sm border border-border border-b-2 bg-card px-1.5 py-px font-mono text-[11px] text-muted-foreground", className)} {...rest} />;
}
