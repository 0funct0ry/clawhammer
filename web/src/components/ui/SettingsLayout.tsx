import type { ReactNode } from "react";
import { Link } from "../../router/Link";
import { cn } from "./cn";

export type SettingsItem = { id: string; label: string; icon?: ReactNode; agentOnly?: boolean };
export type SettingsGroup = { heading?: string; items: SettingsItem[] };

/**
 * Two-column settings page: a sticky left menu of grouped links, then the section (header with title,
 * description and an optional action, followed by children). Props: `groups` (menu), `base` (URL prefix; item hrefs are
 * `${base}/${id}`), `active` (current item id), `agents` (when false, `agentOnly` items are hidden), `title`,
 * `description`, `action`. The active link carries aria-current="page" and an indicator bar.
 */
export function SettingsLayout({ groups, base, active, agents = false, title, description, action, children }: {
  groups: SettingsGroup[]; base: string; active: string; agents?: boolean; title: string; description?: ReactNode; action?: ReactNode; children: ReactNode;
}) {
  return (
    <div className="grid gap-6 md:grid-cols-[210px_1fr]">
      <nav aria-label="Settings" className="md:sticky md:top-16 md:self-start">
        {groups.map((g, gi) => {
          const items = g.items.filter((i) => agents || !i.agentOnly);
          if (items.length === 0) return null;
          return (
            <div key={g.heading ?? gi} className="mb-3">
              {g.heading && <div className="px-2 pb-1 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">{g.heading}</div>}
              {items.map((i) => (
                <Link key={i.id} to={`${base}/${i.id}`} aria-current={active === i.id ? "page" : undefined}
                  className={cn("relative flex items-center gap-2 rounded-md px-2 py-1.5 text-[13px] outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring",
                    active === i.id && "bg-accent font-medium before:absolute before:inset-y-1 before:left-0 before:w-0.5 before:rounded before:bg-primary")}>
                  {i.icon}<span>{i.label}</span>
                </Link>
              ))}
            </div>
          );
        })}
      </nav>
      <section aria-labelledby="settings-title" className="min-w-0">
        <header className="mb-4 flex items-start justify-between gap-3 border-b border-border pb-3">
          <div><h2 id="settings-title" className="text-[17px]">{title}</h2>{description && <p className="mt-0.5 text-[13px] text-muted-foreground">{description}</p>}</div>
          {action}
        </header>
        <div className="flex flex-col gap-4">{children}</div>
      </section>
    </div>
  );
}
