import { useEffect, useState } from "react";
import { Label } from "./Label";
import { Button } from "./ui/Button";
import { Dialog } from "./ui/Dialog";
import { Field } from "./ui/Field";
import { Input } from "./ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type IssueLabel } from "../lib/issues";

/** Colour swatches offered by the label editor (6-digit hex without #). */
export const LABEL_COLORS = ["d73a4a", "e99695", "f9d0c4", "fbca04", "0e8a16", "008672", "1d76db", "0052cc", "5319e7", "d4c5f9", "c5def5", "647081"];

/**
 * Create or edit a label: name, description, colour swatches plus a hex field, with a live preview.
 * Pass `label` to edit (PATCH by name), omit it to create (POST). Calls `onSaved` after the server accepts; errors show inline.
 */
export function LabelDialog({ open, owner, repo, label, onClose, onSaved }: { open: boolean; owner: string; repo: string; label?: IssueLabel; onClose: () => void; onSaved: () => void }) {
  const [name, setName] = useState("");
  const [desc, setDesc] = useState("");
  const [color, setColor] = useState(LABEL_COLORS[0]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!open) return;
    setName(label?.name ?? ""); setDesc(label?.description ?? ""); setColor(label?.color ?? LABEL_COLORS[0]); setErr("");
  }, [open, label]);
  const valid = /^[0-9a-fA-F]{6}$/.test(color);
  const save = async () => {
    if (!name.trim()) { setErr("A name is required."); return; }
    if (!valid) { setErr("Colour must be 6 hex digits."); return; }
    setBusy(true); setErr("");
    const body = { name: name.trim(), description: desc, color };
    const base = `${issuesApi(owner, repo)}/labels`;
    try {
      if (label) await api("PATCH", `${base}/${encodeURIComponent(label.name)}`, body); else await api("POST", base, body);
      onSaved();
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title={label ? "Edit label" : "New label"} onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button disabled={busy} onClick={save}>{label ? "Save changes" : "Create label"}</Button></>}>
      <div className="grid gap-3">
        <div aria-label="Preview"><Label name={name || "label preview"} color={valid ? color : undefined} /></div>
        <Field label="Name" error={err}><Input value={name} onChange={(e) => setName(e.target.value)} autoFocus /></Field>
        <Field label="Description"><Input value={desc} onChange={(e) => setDesc(e.target.value)} /></Field>
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-semibold" id="label-colors">Colour</span>
          <div role="radiogroup" aria-labelledby="label-colors" className="flex flex-wrap gap-1.5">
            {LABEL_COLORS.map((c) => (
              <button key={c} type="button" role="radio" aria-checked={color.toLowerCase() === c} aria-label={`#${c}`} onClick={() => setColor(c)}
                style={{ background: `#${c}` }} className="size-6 cursor-pointer rounded-full border-2 border-transparent aria-checked:border-foreground" />
            ))}
          </div>
          <Input aria-label="Hex colour" className="w-28 font-mono" value={color} maxLength={6} onChange={(e) => setColor(e.target.value.replace(/[^0-9a-fA-F]/g, ""))} />
        </div>
      </div>
    </Dialog>
  );
}
