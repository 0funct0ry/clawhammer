import { Menu } from "./Menu";
import { REACTIONS, type Reaction } from "../lib/issues";

/** Row of reaction pills (emoji + count, highlighted when the viewer reacted) plus an add-reaction menu. Clicking either toggles through `onToggle(emoji)`; `disabled` (signed out) hides the menu. */
export function ReactionBar({ reactions, onToggle, disabled }: { reactions: Reaction[]; onToggle: (emoji: string) => void; disabled?: boolean }) {
  return (
    <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
      {reactions.map((r) => (
        <button key={r.emoji} type="button" className={`chip${r.mine ? " blue" : ""}`} aria-pressed={r.mine} aria-label={`${r.emoji} ${r.count}`} disabled={disabled} onClick={() => onToggle(r.emoji)}>{r.emoji} {r.count}</button>
      ))}
      {!disabled && <Menu label="Add reaction" trigger="☺ +" items={REACTIONS.map((e) => ({ id: e, label: e, onSelect: () => onToggle(e) }))} />}
    </div>
  );
}
