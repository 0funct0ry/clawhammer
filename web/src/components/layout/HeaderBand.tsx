import type { ReactNode } from "react";
import { Tabs, type TabItem } from "../ui/Tabs";

/**
 * Grid-patterned band under the top bar: title row (with `leading` such as an avatar), `actions` on the right,
 * an optional `description` line, `children` (e.g. KPIs) and, when `tabs` is given, underline tabs. Tabs are
 * controlled through `tab`/`onTab`.
 */
export function HeaderBand({ title, leading, actions, description, children, tabs, tab, onTab, tabsLabel = "Sections" }: {
  title: ReactNode; leading?: ReactNode; actions?: ReactNode; description?: ReactNode; children?: ReactNode;
  tabs?: TabItem[]; tab?: string; onTab?: (id: string) => void; tabsLabel?: string;
}) {
  return (
    <section className="gridband border-b border-border bg-card">
      <div className="mx-auto w-full max-w-[1280px] px-4 pt-5 sm:px-6">
        <div className="flex flex-wrap items-center gap-3">
          {leading}
          <h1 className="m-0 min-w-0 flex-1 text-xl font-bold tracking-tight">{title}</h1>
          {actions && <div className="flex items-center gap-2">{actions}</div>}
        </div>
        {description && <p className="mb-0 mt-1.5 text-muted-foreground">{description}</p>}
        {children && <div className="mt-4">{children}</div>}
        {tabs && tab !== undefined && onTab ? <div className="mt-3"><Tabs tabs={tabs} value={tab} onChange={onTab} label={tabsLabel} /></div> : <div className="h-5" />}
      </div>
    </section>
  );
}
