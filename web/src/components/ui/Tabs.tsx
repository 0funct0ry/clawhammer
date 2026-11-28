import { Icon, type IconName } from "../../icons/Icon";
import { useRef } from "react";
import { cn } from "./cn";

export type TabItem = { id: string; label: string; count?: number; icon?: IconName };

/** Underline tabs (role="tablist"). Controlled via `value`/`onChange`; ←/→/Home/End move selection. Render the panel yourself with role="tabpanel". */
export function Tabs({ tabs, value, onChange, label }: { tabs: TabItem[]; value: string; onChange: (id: string) => void; label: string }) {
  const refs = useRef<(HTMLButtonElement | null)[]>([]);
  const go = (i: number) => { const n = (i + tabs.length) % tabs.length; onChange(tabs[n].id); refs.current[n]?.focus(); };
  return (
    <div role="tablist" aria-label={label} className="flex gap-1 overflow-x-auto border-b border-border [scrollbar-width:none]">
      {tabs.map((t, i) => (
        <button key={t.id} ref={(el) => { refs.current[i] = el; }} role="tab" id={`tab-${t.id}`} aria-selected={value === t.id} tabIndex={value === t.id ? 0 : -1} onClick={() => onChange(t.id)}
          onKeyDown={(e) => {
            if (e.key === "ArrowRight") { e.preventDefault(); go(i + 1); }
            else if (e.key === "ArrowLeft") { e.preventDefault(); go(i - 1); }
            else if (e.key === "Home") { e.preventDefault(); go(0); }
            else if (e.key === "End") { e.preventDefault(); go(tabs.length - 1); }
          }}
          className={cn("-mb-px inline-flex shrink-0 cursor-pointer whitespace-nowrap items-center gap-1.5 border-b-2 px-3 py-2 text-[13px] font-semibold", value === t.id ? "border-primary text-foreground" : "border-transparent text-muted-foreground hover:text-foreground")}>
          {t.icon && <Icon name={t.icon} size={14} />}{t.label}
          {t.count !== undefined && <span className="rounded-full bg-muted px-1.5 text-[11px] text-muted-foreground">{t.count}</span>}
        </button>
      ))}
    </div>
  );
}
