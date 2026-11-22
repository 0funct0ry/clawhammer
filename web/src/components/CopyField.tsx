import { Button } from "./Button";
import { Input } from "./Input";
import { toast } from "./toastBus";

/**
 * Read-only text field with a Copy button, used for clone URLs and one-time secrets.
 * `label` names the field for assistive tech; copying raises a toast. If the clipboard API is
 * unavailable the text stays selectable in the field.
 */
export function CopyField({ label, value }: { label: string; value: string }) {
  const copy = async () => {
    try { await navigator.clipboard.writeText(value); toast("Copied"); } catch { toast("Press ⌘C to copy"); }
  };
  return (
    <div className="row" style={{ gap: 6 }}>
      <Input aria-label={label} value={value} readOnly onFocus={(e) => e.currentTarget.select()} className="mono" style={{ flex: 1 }} />
      <Button onClick={copy} aria-label={`Copy ${label}`}>Copy</Button>
    </div>
  );
}
