import type { HTMLAttributes } from "react";
import { cn } from "./cn";

/** Pulsing placeholder block for loading states; size it with className. Hidden from assistive tech. */
export function Skeleton({ className, ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div aria-hidden className={cn("animate-pulse rounded-md bg-muted motion-reduce:animate-none", className)} {...rest} />;
}
