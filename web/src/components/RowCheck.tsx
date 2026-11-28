/**
 * Selection checkbox for a list row. Rendered inside the row's link, so it is a `role="checkbox"` span
 * (not an <input>) carrying `data-select`; the row's click handler turns a click on it into a toggle instead of navigation.
 * Space toggles it when focused. The hit area is 24 px (WCAG 2.2 target size) around a 16 px box.
 */
export function RowCheck({ checked, onToggle, label }: { checked: boolean; onToggle: () => void; label: string }) {
  return (
    <span role="checkbox" aria-checked={checked} aria-label={label} tabIndex={0} data-select=""
      onKeyDown={(e) => { if (e.key === " ") { e.preventDefault(); onToggle(); } }}
      className="inline-flex size-6 flex-none cursor-pointer items-center justify-center">
      <span aria-hidden="true"
        className={`inline-flex size-4 items-center justify-center rounded-sm border text-[11px] leading-none text-primary-foreground ${checked ? "border-primary bg-primary" : "border-input bg-card"}`}>
        {checked ? "✓" : ""}
      </span>
    </span>
  );
}
