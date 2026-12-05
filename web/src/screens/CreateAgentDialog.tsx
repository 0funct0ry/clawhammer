import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { UserPicker } from "../components/UserPicker";
import { Select } from "../components/ui/Select";
import { api } from "../lib/api";
import { CAPABILITIES, CLIENTS, DEFAULT_CAPABILITIES, type Agent } from "../lib/agents";
import { errorText } from "../lib/errorText";

/**
 * Two-step wizard that creates an Agent. Step 1 asks for the handle, client, provider/model and the
 * mandatory Sponsor (a User picker; for an Organization the Sponsor must be a member). Step 2 picks
 * declared capabilities (all but `merge` ticked by default). `org` is the owning Organization slug,
 * absent for a personal Agent (then the Sponsor is you). On Create it POSTs the Agent and mints its
 * first token, and calls `onCreated(agent, secret)`; the caller shows the secret once.
 */
export function CreateAgentDialog({ open, org, me, onClose, onCreated }: { open: boolean; org?: string; me: string; onClose: () => void; onCreated: (a: Agent, secret: string) => void }) {
  const [step, setStep] = useState(1);
  const [slug, setSlug] = useState("");
  const [client, setClient] = useState("claude-code");
  const [provider, setProvider] = useState("");
  const [model, setModel] = useState("");
  const [sponsor, setSponsor] = useState(me);
  const [caps, setCaps] = useState<string[]>(DEFAULT_CAPABILITIES);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const base = org ? `/orgs/${org}/agents` : "/user/agents";
  const create = async () => {
    setErr(""); setBusy(true);
    try {
      const r = await api<{ agent: Agent }>("POST", base, { slug: slug.trim(), sponsor: sponsor.trim(), client, provider, model, capabilities: caps });
      const t = await api<{ secret: string }>("POST", `/agents/${r.agent.slug}/tokens`, { name: "default" });
      setStep(1); setSlug(""); setCaps(DEFAULT_CAPABILITIES);
      onCreated(r.agent, t.secret);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  const toggle = (c: string) => setCaps((cur) => (cur.includes(c) ? cur.filter((x) => x !== c) : [...cur, c]));
  return (
    <Dialog open={open} title={step === 1 ? "New Agent: identity" : "New Agent: capabilities"} onClose={onClose} footer={<>
      <Button onClick={step === 1 ? onClose : () => setStep(1)}>{step === 1 ? "Cancel" : "Back"}</Button>
      {step === 1
        ? <Button variant="pri" disabled={!slug.trim() || !sponsor.trim()} onClick={() => setStep(2)}>Next</Button>
        : <Button variant="pri" disabled={busy} onClick={create}>Create Agent</Button>}
    </>}>
      <div className="form">
        {step === 1 ? <>
          <div className="field"><label htmlFor="ag-slug">Handle</label><Input id="ag-slug" value={slug} onChange={(e) => setSlug(e.target.value)} placeholder="scout" /></div>
          <div className="field"><label>Client</label><Select label="Client" options={CLIENTS.map((c) => ({ value: c, label: c }))} value={client} onChange={setClient} /></div>
          <div className="field"><label htmlFor="ag-provider">Provider</label><Input id="ag-provider" value={provider} onChange={(e) => setProvider(e.target.value)} placeholder="anthropic" /></div>
          <div className="field"><label htmlFor="ag-model">Model</label><Input id="ag-model" value={model} onChange={(e) => setModel(e.target.value)} /></div>
          <div className="field"><label>Sponsor</label><UserPicker label="Sponsor" value={sponsor} onChange={setSponsor} />
            <span className="hint">The accountable User. The Agent can never do more than its Sponsor can.</span></div>
        </> : <div className="field">
          <label>Capabilities</label>
          {CAPABILITIES.map((c) => (
            <label key={c} style={{ display: "flex", gap: 8, alignItems: "center" }}>
              <input type="checkbox" checked={caps.includes(c)} onChange={() => toggle(c)} aria-label={c} />{c}{c === "merge" && <span className="hint">(off by default)</span>}
            </label>
          ))}
        </div>}
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
