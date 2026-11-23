import type { HTMLAttributes } from "react";
import { cn } from "./cn";

/** Issue label chip. `color` is a hex (default muted); the border and fill are tinted from it, as in the mockup `.lbl`. */
export function Label({ color = "#5B6B7F", className, style, children, ...rest }: HTMLAttributes<HTMLSpanElement> & { color?: string }) {
  return (
    <span
      className={cn("inline-flex items-center rounded-full border px-2 text-[11px] font-semibold leading-[18px]", className)}
      style={{ color, borderColor: `color-mix(in srgb, ${color} 35%, transparent)`, background: `color-mix(in srgb, ${color} 10%, transparent)`, ...style }}
      {...rest}
    >
      {children}
    </span>
  );
}
