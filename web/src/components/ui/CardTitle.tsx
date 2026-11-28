import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Card heading (h3). */
export function CardTitle({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("h3", { "data-slot": "CardTitle", className: cn("m-0 text-sm font-bold tracking-tight", className), ...rest });
}
