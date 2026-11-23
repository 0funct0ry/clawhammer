import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Right-aligned slot in a CardHeader for buttons or menus. */
export function CardAction({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("div", { "data-slot": "CardAction", className: cn("ml-auto flex items-center gap-2", className), ...rest });
}
