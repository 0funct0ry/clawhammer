import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Muted helper text under a CardTitle. */
export function CardDescription({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("p", { "data-slot": "CardDescription", className: cn("mt-0.5 text-xs text-muted-foreground", className), ...rest });
}
