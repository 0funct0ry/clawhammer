import type { HTMLAttributes, ReactNode } from "react";
import { cn } from "./cn";

/** Row in a list (issues, commits, members): optional leading icon/avatar, a title + meta block, and a trailing slot. */
export function ListItem({ leading, title, meta, trailing, className, ...rest }: { leading?: ReactNode; title: ReactNode; meta?: ReactNode; trailing?: ReactNode } & Omit<HTMLAttributes<HTMLLIElement>, "title">) {
  return (
    <li className={cn("flex list-none items-center gap-3 border-b border-border-subtle px-4 py-2.5 last:border-0 hover:bg-accent/50", className)} {...rest}>
      {leading && <span className="flex-none">{leading}</span>}
      <span className="min-w-0 flex-1">
        <span className="block truncate font-semibold">{title}</span>
        {meta && <span className="block truncate text-xs text-muted-foreground">{meta}</span>}
      </span>
      {trailing && <span className="ml-auto flex flex-none items-center gap-2">{trailing}</span>}
    </li>
  );
}
