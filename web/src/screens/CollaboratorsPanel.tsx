import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { RolePicker } from "../components/RolePicker";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Grant } from "../lib/orgs";
import { AddPeopleDialog } from "./AddPeopleDialog";

/**
 * Repository settings › Collaborators: direct collaborators and (for Organization Repositories) Team
 * grants, each with a role picker, and an "Add people" dialog. Props: `owner`, `repo`, and `orgOwned` to offer the Team form. Admin only; the server's
 * refusal is shown for everyone else.
 */
export function CollaboratorsPanel({ owner, repo, orgOwned }: { owner: string; repo: string; orgOwned: boolean }) {
  const base = `/repos/${owner}/${repo}`;
  const [grants, setGrants] = useState<Grant[] | null>(null);
  const [open, setOpen] = useState(false);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ grants: Grant[] }>("GET", `${base}/access`).then((r) => setGrants(r.grants), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  const path = (g: Grant) => `${base}/${g.subject_kind === "team" ? "teams" : "collaborators"}/${g.slug}`;
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">Owners always have access. Grants add to that.</span>
        <Button variant="pri" onClick={() => setOpen(true)}>Add people</Button>
      </div>
      <div style={{ padding: "0 14px" }}><FormError message={err} /></div>
      {grants && grants.length === 0 && <EmptyState title="No direct grants" hint="Only owners and people with a grant can write to this Repository." />}
      {grants && grants.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Who</th><th>Role</th><th /></tr></thead>
          <tbody>{grants.map((g) => (
            <tr key={g.subject_kind + g.subject_id}><td>{g.subject_kind === "team" ? `Team ${g.slug}` : g.slug}</td><td><RolePicker value={g.role} label={`Role of ${g.slug}`} onChange={(r) => r !== g.role && act(() => api("PUT", path(g), { role: r }), `${g.slug} is now ${r}`)} /></td>
              <td><Button sm aria-label={`Remove ${g.slug}`} onClick={() => act(() => api("DELETE", path(g)), `Removed ${g.slug}`)}>Remove</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <AddPeopleDialog open={open} base={base} orgOwned={orgOwned} exclude={(grants ?? []).filter((g) => g.subject_kind === "principal").map((g) => g.slug)} onClose={() => setOpen(false)} onAdded={(w) => { setOpen(false); toast(`Added ${w}`); void load(); }} />
    </div>
  );
}
