import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Card body with standard padding. */
export function CardContent({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("div", { "data-slot": "CardContent", className: cn("p-4", className), ...rest });
}
