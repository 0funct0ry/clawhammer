import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { Link } from "../router/Link";
import { CiEntryDialog } from "./CiEntryDialog";
import { DeleteCiEntryDialog } from "./DeleteCiEntryDialog";

interface Entry { name: string; scope: "repo" | "owner"; inherited?: boolean; overrides?: boolean; updated_at: string; updated_by?: string; value?: string }

/**
 * Settings › Pipelines › Secrets or Variables for one scope (`base` = `/repos/o/r`, `/orgs/acme` or `/user`).
 * Lists entries (Secrets: names only; Variables: values too), with New, Update (overwrite) and Delete
 * through Tailwind dialogs. Inherited Owner rows are read-only and link to `ownerSettingsHref`;
 * an own row that hides an Owner row shows an "overrides" chip. Server refusals show inline.
 */
export function CiEntriesPanel({ base, kind, ownerSettingsHref }: { base: string; kind: "secrets" | "variables"; ownerSettingsHref?: string }) {
  const secret = kind === "secrets";
  const noun = secret ? "secret" : "variable";
  const label = secret ? "Secrets" : "Variables";
  const [rows, setRows] = useState<Entry[] | null>(null);
  const [err, setErr] = useState("");
  const [editing, setEditing] = useState<{ name?: string; value?: string } | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);
  const load = useCallback(() => api<Record<string, Entry[]>>("GET", `${base}/${kind}`).then((r) => { setErr(""); setRows(r[kind] ?? []); }, (e) => { setRows(null); setErr(errorText(e)); }), [base, kind]);
  useEffect(() => { void load(); }, [load]);
  const remove = async (name: string) => {
    try { await api("DELETE", `${base}/${kind}/${encodeURIComponent(name)}`); toast(`Deleted ${name}`); } catch (e) { setErr(errorText(e)); }
    setDeleting(null); await load();
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">{secret ? "Secrets are encrypted, write-only and masked in logs." : "Variables are plain values available as vars.NAME."}</span>
        <Button variant="pri" onClick={() => setEditing({})}>New {noun}</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {rows && rows.length === 0 && <EmptyState title={`No ${label} yet`} hint={`${label} are passed to Pipelines. Add one to use it as ${secret ? "secrets" : "vars"}.NAME.`} />}
      {rows && rows.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Name</th>{!secret && <th>Value</th>}<th>Scope</th><th>Updated</th><th /></tr></thead>
          <tbody>{rows.map((r) => (
            <tr key={`${r.scope}:${r.name}`}>
              <td><code>{r.name}</code> {r.overrides && <Chip tone="bronze">overrides owner</Chip>}</td>
              {!secret && <td><code>{r.value}</code></td>}
              <td><Chip>{r.inherited ? "inherited" : r.scope === "repo" ? "repository" : "owner"}</Chip></td>
              <td>{new Date(r.updated_at).toLocaleDateString()}</td>
              <td>{r.inherited
                ? (ownerSettingsHref && <Link to={ownerSettingsHref}>Manage in Organization</Link>)
                : <span className="row" style={{ gap: 6 }}>
                    <Button onClick={() => setEditing({ name: r.name, value: secret ? "" : r.value })} aria-label={`Update ${r.name}`}>Update</Button>
                    <Button onClick={() => setDeleting(r.name)} aria-label={`Delete ${r.name}`}>Delete</Button>
                  </span>}</td>
            </tr>
          ))}</tbody>
        </table>
      )}
      <CiEntryDialog open={editing !== null} base={base} kind={kind} name={editing?.name} initialValue={editing?.value} onClose={() => setEditing(null)} onSaved={() => { toast(`Saved ${noun}`); void load(); }} />
      <DeleteCiEntryDialog name={deleting} noun={noun} onClose={() => setDeleting(null)} onConfirm={remove} />
    </div>
  );
}
