import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { Menu } from "../components/Menu";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { EVENT_GROUPS, FORMATS, type Webhook } from "../lib/webhooks";

/**
 * Create or edit a Webhook (`hook` null = create). Fields: name, payload URL, format (a Menu, never a
 * native select), event picker (everything or a set of groups), branch filter globs for push/pull
 * Events, and a write-only secret: an existing secret is never shown, leaving the field empty keeps it,
 * and "Remove secret" clears it. Warns when no secret is set. `base` is `/repos/{o}/{r}` or `/orgs/{org}`.
 * Calls `onSaved` with the stored Webhook; server errors (such as the SSRF refusal) show inline.
 */
export function WebhookDialog({ open, base, hook, onClose, onSaved }: { open: boolean; base: string; hook: Webhook | null; onClose: () => void; onSaved: (h: Webhook) => void }) {
  const [name, setName] = useState("");
  const [url, setUrl] = useState("");
  const [format, setFormat] = useState<string>("json");
  const [all, setAll] = useState(true);
  const [picked, setPicked] = useState<string[]>([]);
  const [branches, setBranches] = useState("");
  const [secret, setSecret] = useState("");
  const [clear, setClear] = useState(false);
  const [err, setErr] = useState("");
  useEffect(() => {
    if (!open) return;
    setName(hook?.name ?? ""); setUrl(hook?.url ?? ""); setFormat(hook?.format ?? "json");
    const ev = hook?.events ?? ["*"];
    setAll(ev.includes("*")); setPicked(ev.filter((e) => e !== "*"));
    setBranches((hook?.branch_filter ?? []).join(", ")); setSecret(""); setClear(false); setErr("");
  }, [open, hook]);
  const toggle = (p: string) => setPicked((l) => (l.includes(p) ? l.filter((x) => x !== p) : [...l, p]));
  const save = async () => {
    setErr("");
    const body: Record<string, unknown> = {
      name, url, format, events: all ? ["*"] : picked,
      branch_filter: branches.split(",").map((s) => s.trim()).filter(Boolean),
    };
    if (clear) body.secret = ""; else if (secret) body.secret = secret;
    try {
      const h = hook ? await api<Webhook>("PATCH", `${base}/webhooks/${hook.id}`, body) : await api<Webhook>("POST", `${base}/webhooks`, body);
      onSaved(h);
    } catch (e) { setErr(errorText(e)); }
  };
  const willHaveSecret = clear ? false : secret !== "" || !!hook?.secret_set;
  return (
    <Dialog open={open} title={hook ? "Edit Webhook" : "Add Webhook"} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!url.trim() || (!all && picked.length === 0)} onClick={save}>{hook ? "Save Webhook" : "Add Webhook"}</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="wh-name">Name</label><Input id="wh-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="Slack #builds" /></div>
        <div className="field"><label htmlFor="wh-url">Payload URL</label><Input id="wh-url" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://example.com/hook" /></div>
        <div className="field"><label>Format</label>
          <Menu label="Format" trigger={<>{format}</>} items={FORMATS.map((f) => ({ id: f, label: f, onSelect: () => setFormat(f) }))} />
        </div>
        <div className="field"><label>Events</label>
          <label className="row"><input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} /> Send me everything</label>
          {!all && EVENT_GROUPS.map((g) => (
            <label key={g.pattern} className="row"><input type="checkbox" checked={picked.includes(g.pattern)} onChange={() => toggle(g.pattern)} /> {g.label} <code>{g.pattern}</code></label>
          ))}
        </div>
        <div className="field"><label htmlFor="wh-br">Branch filter</label><Input id="wh-br" value={branches} onChange={(e) => setBranches(e.target.value)} placeholder="main, release-*" />
          <span className="hint">Applies to push and Pull Request Events. Empty means all branches.</span></div>
        <div className="field"><label htmlFor="wh-secret">Secret</label>
          <Input id="wh-secret" type="password" autoComplete="off" value={secret} onChange={(e) => { setSecret(e.target.value); setClear(false); }} placeholder={hook?.secret_set ? "•••••••• (set; leave empty to keep)" : "Used to sign each request"} />
          {hook?.secret_set && <Button onClick={() => { setClear(true); setSecret(""); }}>Remove secret</Button>}
          {!willHaveSecret && <p role="note" className="hint">Without a secret requests are not signed, so the receiver cannot verify they come from here.</p>}
        </div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
