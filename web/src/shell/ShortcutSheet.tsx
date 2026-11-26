import { Dialog } from "../components/Dialog";
import { Kbd } from "../components/Kbd";

const rows: [string, string][] = [
  ["Command palette", "⌘K"], ["Search", "/"], ["This sheet", "?"], ["Home", "g h"], ["Issues", "g i"], ["Pull Requests", "g p"], ["Milestones", "g m"], ["Settings", "g s"], ["Explore", "g e"],
  ["Runs", "g r"], ["Code", "g c"], ["Agents", "g a"], ["Leases", "g l"], ["Move in lists", "j / k"], ["Open", "o"],
  ["Create", "c"], ["File finder", "t"], ["Switch ref", "w"], ["Follow log", "f"], ["Next / previous file", "] / ["],
  ["Next / previous failure", "n / p"], ["Submit", "⌘Enter"], ["Close", "Esc"],
];

/** Mockup keyboard sheet (`?`): two columns of action and key, SPEC §19.4. */
export function ShortcutSheet({ open, onClose }: { open: boolean; onClose: () => void }) {
  return (
    <Dialog open={open} title="Keyboard shortcuts" onClose={onClose}>
      <div className="cols">{rows.map(([a, k]) => <div key={a}><span>{a}</span><Kbd>{k}</Kbd></div>)}</div>
    </Dialog>
  );
}
