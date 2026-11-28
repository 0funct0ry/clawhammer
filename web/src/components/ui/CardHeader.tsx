import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Card header row: put a CardTitle/CardDescription on the left and an optional CardAction. */
export function CardHeader({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("div", { "data-slot": "CardHeader", className: cn("flex items-center gap-3 border-b border-border-subtle px-4 py-3", className), ...rest });
}
