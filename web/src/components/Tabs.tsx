import type { ReactNode } from "react";
import { Link } from "../router/Link";

export interface TabItem { id: string; label: ReactNode; to?: string; count?: ReactNode }

/**
 * Two mockup tab styles: `subnav` (underlined page navigation, items are links)
 * and `tabs` (panel header buttons). `extra` renders right-aligned in both modes.
 */
export function Tabs({ items, active, onSelect, variant = "subnav", extra, style }: {
  items: TabItem[]; active: string; onSelect?: (id: string) => void; variant?: "subnav" | "tabs"; extra?: ReactNode; style?: React.CSSProperties;
}) {
  if (variant === "subnav") {
    return (
      <div className="subnav" role="tablist">
        {items.map((t) => (
          <Link key={t.id} to={t.to ?? "#"} role="tab" aria-selected={t.id === active} className={t.id === active ? "on" : ""} onClick={(e) => { if (!t.to) { e.preventDefault(); onSelect?.(t.id); } }}>
            {t.label}{t.count !== undefined && <span className="c">{t.count}</span>}
          </Link>
        ))}
        {extra && <span className="ml-auto flex flex-none items-center gap-1.5 self-center pr-1 text-xs">{extra}</span>}
      </div>
    );
  }
  return (
    <div className="tabs" role="tablist" style={style}>
      {items.map((t) => (
        <button key={t.id} role="tab" aria-selected={t.id === active} className={t.id === active ? "on" : ""} onClick={() => onSelect?.(t.id)}>
          {t.label}{t.count !== undefined && <> {t.count}</>}
        </button>
      ))}
      {extra && <><span style={{ flex: 1 }} />{extra}</>}
    </div>
  );
}
