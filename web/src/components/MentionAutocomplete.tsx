export interface Suggestion { id: string; label: string; hint?: string }

/**
 * Suggestion list shown under a Markdown editor while typing `@name` or `#12`. Buttons keep the editor's
 * focus (mousedown is prevented) and call `onPick` with the chosen suggestion; renders nothing when empty.
 */
export function MentionAutocomplete({ items, onPick }: { items: Suggestion[]; onPick: (s: Suggestion) => void }) {
  if (items.length === 0) return null;
  return (
    <div className="menu" role="listbox" aria-label="Suggestions" style={{ position: "static", display: "block", marginTop: 4 }}>
      {items.map((s) => (
        <button key={s.id} type="button" role="option" aria-selected={false} onMouseDown={(e) => e.preventDefault()} onClick={() => onPick(s)}>
          <span className="ml">{s.label}</span>{s.hint && <span className="hint"> {s.hint}</span>}
        </button>
      ))}
    </div>
  );
}
