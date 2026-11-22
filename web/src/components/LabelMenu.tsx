import { Menu } from "./Menu";
import type { IssueLabel } from "../lib/issues";

/**
 * Dropdown of a Repository's labels, GitHub style: check slot, colour dot, name and description. `selected` names get a check mark; picking one calls
 * `onToggle(name)` (the parent decides whether that filters a list or edits an Issue).
 */
export function LabelMenu({ labels, selected, onToggle, label = "Labels" }: { labels: IssueLabel[]; selected: string[]; onToggle: (name: string) => void; label?: string }) {
  const items = labels.map((l) => ({
    id: l.id,
    label: (
      <span style={{ display: "flex", alignItems: "flex-start", gap: 8, whiteSpace: "normal" }}>
        <span aria-hidden="true" style={{ width: 14, flex: "none" }}>{selected.includes(l.name) ? "✓" : ""}</span>
        <span className="lbldot" style={{ marginTop: 3, background: `#${l.color}` }} aria-hidden="true" />
        <span className="lbltext"><span>{l.name}</span>{l.description && <small>{l.description}</small>}</span>
      </span>
    ),
    onSelect: () => onToggle(l.name),
  }));
  return <Menu label={label} trigger={`${label} ⚙`} items={items.length ? items : [{ id: "none", label: <span className="hint">No labels yet</span>, onSelect: () => {} }]} />;
}
