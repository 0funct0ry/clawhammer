import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Card footer row, e.g. actions. */
export function CardFooter({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("div", { "data-slot": "CardFooter", className: cn("flex items-center gap-2 border-t border-border-subtle bg-secondary/50 px-4 py-3", className), ...rest });
}
