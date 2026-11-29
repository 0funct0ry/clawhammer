import { useState } from "react";
import { CodeView } from "./CodeView";
import { StatusIcon } from "./StatusIcon";
import { Button } from "./ui/Button";
import { Checkbox } from "./ui/Checkbox";
import { DropdownMenu } from "./ui/DropdownMenu";
import { toast } from "./toastBus";
import { Link } from "../router/Link";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Issue } from "../lib/issues";
import { conflictText, pullState, STRATEGIES, type PullStatus } from "../lib/pulls";

/** Shell commands that perform `strategy` by hand (shown under "View command line instructions"). */
export function mergeCommands(url: string, base: string, head: string, strategy: string): string {
  const lines = [`git fetch ${url} ${base} ${head}`, `git switch ${base}`];
  if (strategy === "squash") lines.push(`git merge --squash FETCH_HEAD`, `git commit`);
  else if (strategy === "rebase") lines.push(`git rebase ${base} ${head}`, `git switch ${base}`, `git merge --ff-only ${head}`);
  else if (strategy === "ff") lines.push(`git merge --ff-only ${head}`);
  else lines.push(`git merge --no-ff ${head}`);
  lines.push(`git push origin ${base}`);
  return lines.join("\n");
}

/**
 * The merge box of a Pull Request: one row per requirement (checks, review, conflicts …) with its met/unmet icon, the conflicting files,
 * a split merge button whose ▾ menu picks the strategy (only the Repository's enabled ones), a "Merge when checks pass" checkbox
 * (PUT/DELETE /pulls/{n}/auto-merge; the merge runs once Runs report success), a "Delete branch" checkbox and a collapsible
 * "View command line instructions" with the equivalent commands in a read-only CodeView.
 * The button merges through POST /pulls/{n}/merge with the strategy and `expected_head`, then calls `onMerged`; failures toast.
 * Merged and closed Pull Requests show a one-line summary instead. Signed-out viewers see the requirements only.
 */
export function MergeBox({ base, issue, status, signedIn, onMerged, onReady, owner, repo }: {
  base: string; issue: Issue; status: PullStatus; signedIn: boolean; onMerged: () => void; onReady: () => void; owner?: string; repo?: string;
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
  const auto = async (on: boolean) => {
    try { await api(on ? "PUT" : "DELETE", `${base}/auto-merge`, on ? { strategy: cur?.id } : undefined); toast(on ? "Will merge when checks pass" : "Auto-merge cancelled"); onMerged(); }
    catch (e) { toast(errorText(e), "error"); }
  };
  const url = `${window.location.origin}/${owner ?? "owner"}/${repo ?? "repo"}.git`;
  return (
    <div className="merge">
      {status.requirements.map((r) => <div className="rq" key={`${r.code}:${r.text}`}><StatusIcon s={r.met ? "ok" : r.code === "pull.mergeable" && status.mergeable === "unknown" ? "run" : "err"} />{r.link ? <Link to={r.link}>{r.text}</Link> : <span>{r.text}</span>}</div>)}
      {status.behind > 0 && <div className="rq"><StatusIcon s="warn" /><span>The base branch has {status.behind} newer commit{status.behind === 1 ? "" : "s"}.</span></div>}
      {status.conflicts.length > 0 && (
        <ul className="hint" aria-label="Conflicting files" style={{ margin: "6px 0 6px 24px" }}>
          {status.conflicts.map((c) => <li key={c.path}><code>{c.path}</code>: {conflictText(c.kind)}</li>)}
        </ul>
      )}
      <div className="ft flex flex-wrap items-center gap-3">
        {st === "draft" && signedIn && <Button onClick={onReady}>Ready for review</Button>}
        {signedIn && cur && (
          <>
            <span className="inline-flex">
              <Button variant="success" className="rounded-r-none" disabled={!status.can_merge || busy} onClick={merge}>{cur.label}</Button>
              <DropdownMenu label="Merge strategy" trigger="▾" align="start" triggerClassName="h-8 min-w-6 rounded-r-md bg-success px-2 text-success-foreground hover:opacity-90"
                items={allowed.map((s) => ({ label: `${s.label} — ${s.hint}`, onSelect: () => setPick(s.id) }))} />
            </span>
            <Checkbox label="Merge when checks pass" checked={!!p?.auto_merge} onChange={(e) => void auto(e.target.checked)} />
            <Checkbox label="Delete branch after merge" checked={del} onChange={(e) => setDel(e.target.checked)} />
          </>
        )}
        {!signedIn && <span className="hint">Sign in to merge.</span>}
      </div>
      {p?.auto_merge && <p className="hint m-0 px-3 pb-2">Set to merge when checks pass ({STRATEGIES.find((s) => s.id === p.auto_merge_strategy)?.label ?? "default strategy"}).</p>}
      {p && cur && (
        <details className="border-t border-border-subtle px-3 py-2">
          <summary className="cursor-pointer text-xs font-semibold text-muted-foreground">View command line instructions</summary>
          <div className="mt-2"><CodeView code={mergeCommands(url, p.base_ref, p.head_ref, cur.id)} lang="text" /></div>
        </details>
      )}
    </div>
  );
}
