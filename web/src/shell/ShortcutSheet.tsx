import { Dialog } from "../components/Dialog";
import { Kbd } from "../components/Kbd";

const groups: [string, [string, string][]][] = [
  ["Global", [["Command palette", "⌘K"], ["Search", "/"], ["This sheet", "?"], ["Close", "Esc"], ["Home", "g h"], ["Issues", "g i"], ["Pull Requests", "g p"], ["Milestones", "g m"],
    ["Explore", "g e"], ["Runs", "g r"], ["Code", "g c"], ["Agents", "g a"], ["Leases", "g l"], ["Settings", "g s"], ["Create", "c"]]],
  ["Lists", [["Move down / up", "j / k"], ["Open", "o"], ["Select", "x"]]],
  ["Code and reviews", [["File finder", "t"], ["Switch ref", "w"], ["Edit", "e"], ["Reply", "r"], ["Next / previous file", "] / ["], ["Submit", "⌘Enter"]]],
  ["Run log", [["Follow log", "f"], ["Next / previous failure", "n / p"]]],
];

/** Mockup keyboard sheet (`?`): the keys of SPEC §19.4 in groups (Global, Lists, Code and reviews, Run log), each a row of action and key. */
export function ShortcutSheet({ open, onClose }: { open: boolean; onClose: () => void }) {
  return (
    <Dialog open={open} title="Keyboard shortcuts" onClose={onClose}>
      {groups.map(([h, rows]) => (
        <section key={h} aria-label={h}>
          <h3 className="mb-1 mt-3 text-xs font-semibold uppercase text-muted-foreground">{h}</h3>
          <div className="cols">{rows.map(([a, k]) => <div key={a}><span>{a}</span><Kbd>{k}</Kbd></div>)}</div>
        </section>
      ))}
    </Dialog>
  );
}
