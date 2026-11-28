import type { ReactNode } from "react";
import { Tabs, type TabItem } from "../ui/Tabs";

/**
 * Grid-patterned band under the top bar: title row (with `leading` such as an avatar), `actions` on the right,
 * an optional `description` line, `children` (e.g. KPIs) and, when `tabs` is given, underline tabs. Tabs are
 * controlled through `tab`/`onTab`. `hero` lays the band out like the dashboard greeting: a larger title with the description under it, and `actions` (the KPIs) on the right, with no tabs. `bleed` is for bands rendered inside a page container: the band then spans the whole window width and cancels the container's top padding.
 */
export function HeaderBand({ title, leading, actions, description, children, tabs, tab, onTab, tabsLabel = "Sections", bleed, hero }: {
  title: ReactNode; leading?: ReactNode; actions?: ReactNode; description?: ReactNode; children?: ReactNode;
  tabs?: TabItem[]; tab?: string; onTab?: (id: string) => void; tabsLabel?: string; bleed?: boolean; hero?: boolean;
}) {
  if (hero) {
    return (
      <section className="gridband border-b border-border bg-card">
        <div className="mx-auto flex w-full max-w-[1280px] flex-wrap items-center gap-5 px-4 py-[22px] sm:px-6">
          {leading}
          <div className="min-w-0"><h1 className="m-0 text-[26px] font-bold tracking-[-0.03em]">{title}</h1>{description && <p className="m-0 mt-1 text-muted-foreground">{description}</p>}</div>
          {actions && <div className="flex gap-7 sm:ml-auto">{actions}</div>}
        </div>
      </section>
    );
  }
  return (
    <section className={`gridband border-b border-border bg-card${bleed ? " bleed" : ""}`}>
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
