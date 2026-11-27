import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { Input } from "../components/ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

type Label = { id: string; name: string; color: string; description: string };

/** Organization settings › Labels: lists the Organization-wide labels (name, color swatch, description) and lets owners add or delete them. Props: `org` slug. */
export function OrgLabelsPanel({ org }: { org: string }) {
  const base = `/orgs/${org}/labels`;
  const [labels, setLabels] = useState<Label[] | null>(null);
  const [name, setName] = useState("");
  const [color, setColor] = useState("888888");
  const [desc, setDesc] = useState("");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ labels: Label[] }>("GET", base).then((r) => setLabels(r.labels), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  return (
    <div>
      <div className="flex flex-wrap items-center gap-2 p-3">
        <Input aria-label="Label name" placeholder="bug" value={name} onChange={(e) => setName(e.target.value)} className="max-w-40" />
        <Input aria-label="Label color" value={color} onChange={(e) => setColor(e.target.value)} className="max-w-28 font-mono" />
        <Input aria-label="Label description" placeholder="Description" value={desc} onChange={(e) => setDesc(e.target.value)} className="max-w-64" />
        <Button variant="pri" disabled={!name} onClick={() => act(async () => { await api("POST", base, { name, color, description: desc }); setName(""); setDesc(""); }, `Added ${name}`)}>Add label</Button>
      </div>
      <div className="px-3"><FormError message={err} /></div>
      {labels && labels.length === 0 && <EmptyState title="No labels yet" hint="Organization labels are shared by the Organization's Repositories." />}
      {labels && labels.length > 0 && <div className="list">{labels.map((l) => (
        <div key={l.id}><span aria-hidden className="inline-block size-3 rounded-full" style={{ background: `#${l.color}` }} /> <b>{l.name}</b> <span className="hint">{l.description}</span>
          <span className="end"><Button sm aria-label={`Delete ${l.name}`} onClick={() => act(() => api("DELETE", `${base}/${encodeURIComponent(l.name)}`), `Deleted ${l.name}`)}>Delete</Button></span></div>
      ))}</div>}
    </div>
  );
}
