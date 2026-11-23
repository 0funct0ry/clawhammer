import type { ReactNode } from "react";
import { cn } from "./cn";

/** Input with a leading icon/text and/or trailing slot inside one bordered box. Pass the real `<Input>`-like control as children (it is un-bordered). */
export function InputGroup({ leading, trailing, children, className }: { leading?: ReactNode; trailing?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <div className={cn("flex h-8 items-center gap-2 rounded-md border border-input bg-card px-2.5 text-muted-foreground focus-within:outline-2 focus-within:outline-ring", className)}>
      {leading}
      <div className="min-w-0 flex-1 [&_input]:h-full [&_input]:w-full [&_input]:border-0 [&_input]:bg-transparent [&_input]:p-0 [&_input]:text-foreground [&_input]:outline-none">{children}</div>
      {trailing}
    </div>
  );
}
