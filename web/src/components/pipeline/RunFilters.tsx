import { DropdownMenu, type MenuEntry } from "../ui/DropdownMenu";
import { Input } from "../ui/Input";

export interface RunFilterState { q: string; pipeline: string; branch: string; status: string; trigger: string }
export const NO_FILTERS: RunFilterState = { q: "", pipeline: "", branch: "", status: "", trigger: "" };
export const STATUS_CHOICES = ["queued", "running", "success", "failure", "cancelled"];
export const TRIGGER_CHOICES = ["push", "pr", "tag", "manual"];

/**
 * The Runs filter row: a text box (matches title, Pipeline and ref in the loaded Runs) and Tailwind menus for Pipeline, Branch,
 * Status and Trigger. Choosing the active entry again clears that filter. `pipelines` and `branches` are the choices on offer.
 */
export function RunFilters({ value, onChange, pipelines, branches }: { value: RunFilterState; onChange: (v: RunFilterState) => void; pipelines: string[]; branches: string[] }) {
  const set = (k: keyof RunFilterState, v: string) => onChange({ ...value, [k]: value[k] === v ? "" : v });
  const menu = (k: Exclude<keyof RunFilterState, "q">, title: string, choices: string[]) => {
    const items: MenuEntry[] = choices.length ? choices.map((c) => ({ label: c, checked: value[k] === c, onSelect: () => set(k, c) })) : [{ type: "label", label: `No ${title.toLowerCase()}s` }];
    return (
      <DropdownMenu key={k} label={`Filter by ${title.toLowerCase()}`} triggerClassName="h-8 rounded-md border border-input bg-card px-2.5 text-[13px] hover:bg-accent"
        trigger={<>{title}{value[k] && <b className="font-semibold">: {value[k]}</b>} <span aria-hidden>▾</span></>} items={items} />
    );
  };
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2">
      <Input type="search" aria-label="Filter Runs" placeholder="Filter Runs" className="w-60" value={value.q} onChange={(e) => onChange({ ...value, q: e.target.value })} />
      {menu("pipeline", "Pipeline", pipelines)}
      {menu("branch", "Branch", branches)}
      {menu("status", "Status", STATUS_CHOICES)}
      {menu("trigger", "Trigger", TRIGGER_CHOICES)}
    </div>
  );
}
