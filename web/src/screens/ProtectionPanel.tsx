import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { summarize, type ProtectionRule } from "../lib/protection";
import { AddProtectionDialog } from "./AddProtectionDialog";

/**
 * Repository settings › Protection: lists the protection rules (pattern, kind and a summary of what
 * each enforces; `kind` limits the list to branch or tag rules), adds rules through a dialog with a live pattern preview and removes them. Visible
 * to Repository admins; the server refuses everyone else and the panel shows that error.
 */
export function ProtectionPanel({ owner, repo, kind }: { owner: string; repo: string; kind?: "branch" | "tag" }) {
  const base = `/repos/${owner}/${repo}/protection`;
  const [rules, setRules] = useState<ProtectionRule[] | null>(null);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const load = useCallback(() => api<{ rules: ProtectionRule[] }>("GET", base).then((r) => setRules(r.rules), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const shown = (rules ?? []).filter((r) => !kind || r.kind === kind);
  const remove = async (r: ProtectionRule) => {
    try { await api("DELETE", `${base}/${r.id}`); toast(`Removed protection of ${r.pattern}`); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">When several rules match a ref, the strictest value of each setting applies.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>Add rule</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {rules && shown.length === 0 && <EmptyState title="No protection rules" hint="Protect main to require reviews, signatures and checks before changes land." />}
      {rules && shown.length > 0 && (
        <div className="list">{shown.map((r) => (
          <div key={r.id}><code>{r.pattern}</code><span className="hint">{summarize(r.rules)}</span>
            <span className="end"><Chip tone="bronze">{r.kind}</Chip> <Button onClick={() => remove(r)} aria-label={`Remove ${r.pattern}`}>Remove</Button></span></div>
        ))}</div>
      )}
      <AddProtectionDialog open={adding} owner={owner} repo={repo} onClose={() => setAdding(false)} onAdded={() => { setAdding(false); toast("Protection rule added"); void load(); }} />
    </div>
  );
}
