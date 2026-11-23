import { useState } from "react";
import { api } from "../../lib/api";
import { ago, repoApi, short } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { Button } from "../ui/Button";
import { Card } from "../ui/Card";

export interface TrashedBranch { name: string; sha: string; deleted_by: string; deleted_at: string }

/**
 * Card listing branches deleted in the last 30 days with a Restore button each. POSTs
 * /repos/{o}/{r}/branches/restore and calls `onRestored`. Renders nothing when the list is empty.
 */
export function DeletedBranches({ owner, repo, items, onRestored }: { owner: string; repo: string; items: TrashedBranch[]; onRestored: () => void }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  if (items.length === 0) return null;
  const restore = async (name: string) => {
    setBusy(name); setErr("");
    try { await api("POST", `${repoApi(owner, repo)}/branches/restore`, { name }); onRestored(); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(""); }
  };
  return (
    <Card className="mt-4">
      <h3 className="m-0 border-b border-border px-4 py-2.5 text-sm font-semibold">Deleted branches <span className="font-normal text-muted-foreground">· restorable for 30 days</span></h3>
      {err && <p role="alert" className="m-0 px-4 pt-2 text-[13px] text-destructive">{err}</p>}
      <ul className="m-0 list-none p-0">
        {items.map((b) => (
          <li key={b.name} className="flex items-center gap-3 border-b border-border-subtle px-4 py-2 last:border-0">
            <span className="flex-1"><code>{b.name}</code> <span className="text-xs text-muted-foreground">{short(b.sha)} · deleted by {b.deleted_by} {ago(b.deleted_at)}</span></span>
            <Button size="sm" variant="outline" loading={busy === b.name} onClick={() => restore(b.name)}>Restore</Button>
          </li>
        ))}
      </ul>
    </Card>
  );
}
