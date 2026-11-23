import { DropdownMenu } from "./ui/DropdownMenu";
import { Button } from "./ui/Button";
import type { IssueLabel, Milestone, Person } from "../lib/issues";

export type BulkChange = { state?: "open" | "closed"; add_labels?: string[]; assignees?: string[]; milestone?: string };

/**
 * Actions for the selected rows of a list, shown in place of the filters: "N selected", Close, Reopen and Label / Assign / Milestone menus.
 * It only reports the chosen change through `onApply`; the list sends the bulk request and shows per-item failures.
 * Pull Requests omit Assign (they use reviewers).
 */
export function BulkActionBar({ count, labels, milestones, people, canAssign = true, onApply, onClear }: {
  count: number; labels: IssueLabel[]; milestones: Milestone[]; people: Person[]; canAssign?: boolean; onApply: (c: BulkChange) => void; onClear: () => void;
}) {
  const trig = "h-7 rounded-md px-2 text-xs font-medium hover:bg-accent";
  return (
    <div className="flex flex-1 flex-wrap items-center gap-1">
      <span role="status" className="mr-auto pl-2 text-xs font-semibold">{count} selected</span>
      <Button size="sm" variant="outline" onClick={() => onApply({ state: "closed" })}>Close</Button>
      <Button size="sm" variant="outline" onClick={() => onApply({ state: "open" })}>Reopen</Button>
      <DropdownMenu label="Add label to selected" trigger="Label ▾" triggerClassName={trig}
        items={labels.length ? labels.map((l) => ({ label: l.name, onSelect: () => onApply({ add_labels: [l.name] }) })) : [{ type: "label", label: "No labels yet" }]} />
      {canAssign && <DropdownMenu label="Assign selected" trigger="Assign ▾" triggerClassName={trig}
        items={[{ label: "Me", onSelect: () => onApply({ assignees: ["@me"] }) }, ...people.map((p) => ({ label: p.slug, onSelect: () => onApply({ assignees: [p.slug] }) }))]} />}
      <DropdownMenu label="Set milestone on selected" trigger="Milestone ▾" triggerClassName={trig}
        items={[{ label: "No milestone", onSelect: () => onApply({ milestone: "" }) }, ...milestones.map((m) => ({ label: m.title, onSelect: () => onApply({ milestone: m.title }) }))]} />
      <Button size="sm" variant="ghost" onClick={onClear}>Clear</Button>
    </div>
  );
}
