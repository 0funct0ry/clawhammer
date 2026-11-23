import { useState } from "react";
import { Button } from "./Button";
import { Menu } from "./Menu";
import { StatusIcon } from "./StatusIcon";
import { toast } from "./toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Issue } from "../lib/issues";
import { conflictText, pullState, STRATEGIES, type PullStatus } from "../lib/pulls";

/**
 * The merge box of a Pull Request: every requirement with its met/unmet icon, the conflicting files
 * when the merge engine found any, and a split button whose menu picks the merge strategy (only the
 * Repository's enabled ones). The button merges through POST /pulls/{n}/merge with the chosen
 * strategy and `expected_head`, then calls `onMerged`; failures show as a toast. Merged and closed
 * Pull Requests show a one-line summary instead. Signed-out viewers see the requirements only.
 */
export function MergeBox({ base, issue, status, signedIn, onMerged, onReady }: {
  base: string; issue: Issue; status: PullStatus; signedIn: boolean; onMerged: () => void; onReady: () => void;
}) {
  const [pick, setPick] = useState<string>("");
  const [del, setDel] = useState(status.settings.delete_branch_on_merge);
  const [busy, setBusy] = useState(false);
  const st = pullState(issue);
  const p = issue.pull;
  if (st === "merged" && p) return <div className="merge"><div className="rq"><StatusIcon s="ok" /><span>Merged into <code>{p.base_ref}</code> ({p.merge_strategy}) as <code>{p.merge_sha.slice(0, 7)}</code></span></div></div>;
  if (st === "closed") return <div className="merge"><div className="rq"><StatusIcon s="skip" /><span>This Pull Request is closed.</span></div></div>;
  const allowed = STRATEGIES.filter((s) => status.strategies.includes(s.id));
  const cur = allowed.find((s) => s.id === pick) ?? allowed[0];
  const merge = async () => {
    if (!cur) return;
    setBusy(true);
    try {
      await api("POST", `${base}/merge`, { strategy: cur.id, delete_branch: del, expected_head: p?.head_sha });
      toast("Merged");
      onMerged();
    } catch (e) { toast(errorText(e), "error"); } finally { setBusy(false); }
  };
  return (
    <div className="merge">
      {status.requirements.map((r) => <div className="rq" key={r.code}><StatusIcon s={r.met ? "ok" : r.code === "pull.mergeable" && status.mergeable === "unknown" ? "run" : "err"} /><span>{r.text}</span></div>)}
      {status.behind > 0 && <div className="rq"><StatusIcon s="warn" /><span>The base branch has {status.behind} newer commit{status.behind === 1 ? "" : "s"}.</span></div>}
      {status.conflicts.length > 0 && (
        <ul className="hint" aria-label="Conflicting files" style={{ margin: "6px 0 6px 24px" }}>
          {status.conflicts.map((c) => <li key={c.path}><code>{c.path}</code>: {conflictText(c.kind)}</li>)}
        </ul>
      )}
      <div className="ft">
        {st === "draft" && signedIn && <Button variant="pri" onClick={onReady}>Ready for review</Button>}
        {signedIn && cur && (
          <>
            <Button variant="ok" disabled={!status.can_merge || busy} onClick={merge}>{cur.label}</Button>
            <Menu label="Merge strategy" trigger="▾" items={allowed.map((s) => ({ id: s.id, label: <span style={{ whiteSpace: "normal" }}><b>{s.label}</b><br /><small className="hint">{s.hint}</small></span>, onSelect: () => setPick(s.id) }))} />
            <label className="hint"><input type="checkbox" checked={del} onChange={(e) => setDel(e.target.checked)} /> Delete the head branch</label>
          </>
        )}
        {!signedIn && <span className="hint">Sign in to merge.</span>}
      </div>
    </div>
  );
}
