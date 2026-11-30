import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { Textarea } from "../components/ui/Textarea";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

/**
 * Dialog to create a Secret or Variable, or to overwrite an existing one.
 * `base` is the scope's API prefix (`/repos/o/r`, `/orgs/acme`, `/user`). With `name` set the
 * name is fixed and only the value changes; a Secret's current value is never shown (the field
 * starts empty with a "hidden" placeholder). After saving a Secret shorter than 4 bytes the
 * server's `too_short_to_mask` warning is shown and the dialog stays open until dismissed.
 */
export function CiEntryDialog({ open, base, kind, name, initialValue = "", onClose, onSaved }: {
  open: boolean; base: string; kind: "secrets" | "variables"; name?: string; initialValue?: string; onClose: () => void; onSaved: () => void;
}) {
  const secret = kind === "secrets";
  const noun = secret ? "secret" : "variable";
  const [n, setN] = useState(name ?? "");
  const [value, setValue] = useState(initialValue);
  const [err, setErr] = useState("");
  const [warn, setWarn] = useState(false);
  useEffect(() => { if (open) { setN(name ?? ""); setValue(initialValue); setErr(""); setWarn(false); } }, [open, name, initialValue]);
  const save = async () => {
    setErr("");
    try {
      const r = await api<{ warnings?: string[] } | undefined>("PUT", `${base}/${kind}/${encodeURIComponent(n)}`, { value });
      onSaved();
      if (r?.warnings?.includes("too_short_to_mask")) setWarn(true); else onClose();
    } catch (e) { setErr(errorText(e)); }
  };
  const title = name ? `Update ${noun} ${name}` : `New ${noun}`;
  return (
    <Dialog open={open} title={title} onClose={onClose} footer={warn ? <Button variant="pri" onClick={onClose}>Done</Button> : <>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!n || (secret && !value)} onClick={save}>{name ? "Update" : `Add ${noun}`}</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="ci-name">Name</label>
          <Input id="ci-name" value={n} disabled={!!name || warn} onChange={(e) => setN(e.target.value.toUpperCase())} placeholder="MY_TOKEN" />
          <span className="hint">Upper-case letters, digits and underscores; cannot start with CLAWHAMMER_.</span></div>
        <div className="field"><label htmlFor="ci-value">Value</label>
          <Textarea id="ci-value" rows={4} value={value} disabled={warn} onChange={(e) => setValue(e.target.value)} placeholder={secret && name ? "••••• (hidden)" : ""} spellCheck={false} />
          {secret && <span className="hint">Write-only: the value is encrypted and never shown again.</span>}</div>
        {warn && <p role="status" className="hint">Saved, but this value is shorter than 4 bytes, so it is too short to mask in logs.</p>}
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
