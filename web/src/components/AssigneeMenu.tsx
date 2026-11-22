import { Avatar } from "./Avatar";
import { Menu } from "./Menu";
import type { Person } from "../lib/issues";

/** Dropdown of people (Users and Agents) to assign or filter by; `selected` slugs get a check mark and picking one calls `onToggle(slug)`. */
export function AssigneeMenu({ people, selected, onToggle, label = "Assignee" }: { people: Person[]; selected: string[]; onToggle: (slug: string) => void; label?: string }) {
  const items = people.map((p) => ({
    id: p.id,
    label: <><span aria-hidden="true">{selected.includes(p.slug) ? "✓ " : " "}</span><Avatar who={p.slug} sm /> {p.slug}</>,
    onSelect: () => onToggle(p.slug),
  }));
  return <Menu label={label} trigger={label} items={items.length ? items : [{ id: "none", label: <span className="hint">No one to pick</span>, onSelect: () => {} }]} />;
}
