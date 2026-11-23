import { DropdownMenu, type MenuEntry } from "./ui/DropdownMenu";
import { Checkbox } from "./ui/Checkbox";
import { filterValue, setFilter, toggleFilter, type IssueLabel, type Milestone, type Person } from "../lib/issues";
import { hasFilter } from "../lib/issues";

const SORTS: [string, string][] = [["updated", "Recently updated"], ["created", "Newest"], ["created-asc", "Oldest"], ["comments", "Most commented"], ["updated-asc", "Least recently updated"]];
const TRIGGER = "h-7 rounded-md px-2 text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground";

/**
 * The filter bar under an Issue or Pull Request list toolbar: a select-all checkbox, then dropdown filters
 * Label (multi), Milestone, Author, Assignee (Issues) or Reviewer (Pull Requests), and Sort. Each choice rewrites the search query
 * (`label:`, `milestone:`, `author:`, `assignee:`/`review-requested:`, `sort:`) through `onQuery`, so the query box stays the single source of truth.
 * When `selected` > 0 the filters are replaced by `bulk` (the BulkActionBar).
 */
export function FilterBar({ kind, q, onQuery, labels, milestones, people, total, selected, onSelectAll, bulk }: {
  kind: "issues" | "pulls"; q: string; onQuery: (q: string) => void; labels: IssueLabel[]; milestones: Milestone[]; people: Person[];
  total: number; selected: number; onSelectAll: (all: boolean) => void; bulk?: React.ReactNode;
}) {
  const who = kind === "pulls" ? "review-requested" : "assignee";
  const single = (key: string, options: { value: string; label: string }[]): MenuEntry[] => {
    const cur = filterValue(q, key);
    return [{ label: "Any", checked: cur === "", onSelect: () => onQuery(setFilter(q, key, "")) },
      ...options.map((o) => ({ label: o.label, checked: cur === o.value, onSelect: () => onQuery(setFilter(q, key, cur === o.value ? "" : o.value)) }))];
  };
  const personOpts = [{ value: "@me", label: "Me" }, ...people.map((p) => ({ value: p.slug, label: p.slug }))];
  return (
    <div role="toolbar" aria-label="Filters" className="flex min-h-10 flex-wrap items-center gap-1 border-b border-border bg-secondary px-3 py-1.5">
      <Checkbox aria-label="Select all" checked={total > 0 && selected === total} onChange={(e) => onSelectAll(e.target.checked)} />
      {selected > 0 ? bulk : (
        <>
          <span className="mr-auto pl-2 text-xs text-muted-foreground">Select to close, label or assign in bulk</span>
          <DropdownMenu label="Filter by label" trigger="Label ▾" triggerClassName={TRIGGER}
            items={labels.length ? labels.map((l) => ({ label: l.name, checked: hasFilter(q, "label", l.name), onSelect: () => onQuery(toggleFilter(q, "label", l.name)) })) : [{ type: "label", label: "No labels yet" }]} />
          <DropdownMenu label="Filter by milestone" trigger="Milestone ▾" triggerClassName={TRIGGER}
            items={single("milestone", milestones.map((m) => ({ value: m.title, label: m.title })))} />
          <DropdownMenu label="Filter by author" trigger="Author ▾" triggerClassName={TRIGGER} items={single("author", personOpts)} />
          <DropdownMenu label={kind === "pulls" ? "Filter by reviewer" : "Filter by assignee"} trigger={kind === "pulls" ? "Reviewer ▾" : "Assignee ▾"} triggerClassName={TRIGGER} items={single(who, personOpts)} />
          <DropdownMenu label="Sort" trigger="Sort ▾" align="end" triggerClassName={TRIGGER}
            items={SORTS.map(([v, l]) => ({ label: l, checked: (filterValue(q, "sort") || "updated") === v, onSelect: () => onQuery(setFilter(q, "sort", v === "updated" ? "" : v)) }))} />
        </>
      )}
    </div>
  );
}
