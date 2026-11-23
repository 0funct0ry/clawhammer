import type { HTMLAttributes } from "react";
import { cn } from "./cn";

/** Joins adjacent Buttons into one segmented control (shared borders, outer corners only). role="group". */
export function ButtonGroup({ className, ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div role="group" className={cn("inline-flex [&>*]:rounded-none [&>*:first-child]:rounded-l-md [&>*:last-child]:rounded-r-md [&>*:not(:first-child)]:-ml-px", className)} {...rest} />;
}
