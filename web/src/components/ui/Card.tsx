import { createElement, type HTMLAttributes } from "react";
import { cn } from "./cn";

/** Card container (the surface). Compose with CardHeader, CardContent and CardFooter. */
export function Card({ className, ...rest }: HTMLAttributes<HTMLElement>) {
  return createElement("section", { "data-slot": "Card", className: cn("rounded-lg border border-border bg-card text-card-foreground shadow-sm", className), ...rest });
}
