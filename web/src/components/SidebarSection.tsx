import type { ReactNode } from "react";
import { Icon } from "../icons/Icon";
import { Popover } from "./ui/Popover";

/**
 * One section of the Issue / Pull Request sidebar: a small heading with, when `picker` is given, a gear button (named "Edit {title}")
 * that opens the picker in a Popover, then the current value as `children`. Without `picker` (signed out, or no right to change it) there is no gear.
 */
export function SidebarSection({ title, picker, children }: { title: string; picker?: ReactNode | ((close: () => void) => ReactNode); children: ReactNode }) {
  return (
    <section className="border-b border-border-subtle py-3 first:pt-0 last:border-0">
      <div className="mb-1.5 flex items-center justify-between">
        <h5 className="m-0 text-xs font-bold uppercase tracking-[0.05em] text-muted-foreground">{title}</h5>
        {picker && <Popover label={`Edit ${title.toLowerCase()}`} align="end" triggerClassName="rounded-md p-1 text-muted-foreground hover:bg-accent hover:text-foreground" trigger={<Icon name="settings" size={14} />}>{picker}</Popover>}
      </div>
      <div className="text-[13px]">{children}</div>
    </section>
  );
}
