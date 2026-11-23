import { cn } from "../components/ui/cn";

export interface FilterItem { id: string; label: string; token: string }

/** Left filter menu of the global lists (role="navigation"): one button per filter (aria-current on the chosen one), then a "Repositories" group of repo filters. Selecting a repo again clears it. */
export function FilterNav({ items, value, onChange, repos, repo, onRepo }: { items: FilterItem[]; value: string; onChange: (id: string) => void; repos: string[]; repo: string; onRepo: (r: string) => void }) {
  const btn = (on: boolean) => cn("flex w-full items-center rounded-md px-2.5 py-1.5 text-left text-[13px] hover:bg-secondary", on ? "bg-secondary font-semibold text-foreground" : "text-muted-foreground");
  return (
    <nav aria-label="Filters" className="grid content-start gap-0.5">
      {items.map((i) => <button key={i.id} type="button" className={btn(value === i.id)} aria-current={value === i.id ? "true" : undefined} onClick={() => onChange(i.id)}>{i.label}</button>)}
      {repos.length > 0 && <>
        <div className="mt-3 px-2.5 pb-1 text-[11px] font-semibold uppercase tracking-wide text-subtle">Repositories</div>
        {repos.map((r) => <button key={r} type="button" className={cn(btn(repo === r), "truncate")} aria-pressed={repo === r} onClick={() => onRepo(repo === r ? "" : r)}>{r}</button>)}
      </>}
    </nav>
  );
}
