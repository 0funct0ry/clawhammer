import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { blocks, EMPTY_RULES, type ProtectionRules } from "../lib/protection";

const FLAGS: [keyof ProtectionRules, string][] = [
  ["require_pr", "Require a Pull Request (no direct pushes)"], ["require_human_approval", "Require an approval from a User"],
  ["dismiss_stale_approvals", "Dismiss approvals when new commits are pushed"], ["require_codeowner_review", "Require a code owner approval"],
  ["require_signed_commits", "Require verified signatures on every new commit"], ["require_linear_history", "Forbid merge commits"],
  ["block_force_push", "Block force pushes"], ["block_deletion", "Block deleting the ref"],
];

/**
 * Dialog to add a protection rule: a branch or tag pattern, a live preview of the refs it matches
 * ("matches main, release/1.0", from `GET /protection/preview`), the approval count, a list of
 * required checks and the rule switches. POSTs to `/repos/{owner}/{repo}/protection`, then calls `onAdded`.
 */
export function AddProtectionDialog({ open, owner, repo, onClose, onAdded }: { open: boolean; owner: string; repo: string; onClose: () => void; onAdded: () => void }) {
  const base = `/repos/${owner}/${repo}/protection`;
  const [kind, setKind] = useState<"branch" | "tag">("branch");
  const [pattern, setPattern] = useState("");
  const [rules, setRules] = useState<ProtectionRules>(EMPTY_RULES);
  const [checks, setChecks] = useState("");
  const [matches, setMatches] = useState<string[]>([]);
  const [err, setErr] = useState("");
  useEffect(() => {
    if (!open || !pattern.trim()) { setMatches([]); return; }
    const t = setTimeout(() => {
      api<{ matches: string[] }>("GET", `${base}/preview?kind=${kind}&pattern=${encodeURIComponent(pattern.trim())}`).then((r) => setMatches(r.matches), () => setMatches([]));
    }, 200);
    return () => clearTimeout(t);
  }, [open, pattern, kind, base]);
  const add = async () => {
    setErr("");
    const required_checks = checks.split(",").map((c) => c.trim()).filter(Boolean);
    try {
      await api("POST", base, { kind, pattern: pattern.trim(), rules: { ...rules, required_checks } });
      setPattern(""); setRules(EMPTY_RULES); setChecks("");
      onAdded();
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title="Add protection rule" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!pattern.trim()} onClick={add}>Add rule</Button>
    </>}>
      <div className="form">
        <div className="field"><label>Applies to</label>
          <div className="row"><Button variant={kind === "branch" ? "pri" : undefined} onClick={() => setKind("branch")}>Branches</Button><Button variant={kind === "tag" ? "pri" : undefined} onClick={() => setKind("tag")}>Tags</Button></div></div>
        <div className="field"><label htmlFor="pr-pattern">Pattern</label><Input id="pr-pattern" value={pattern} onChange={(e) => setPattern(e.target.value)} placeholder="main or release/*" />
          {pattern.trim() && <span className="hint">{matches.length ? `matches ${matches.join(", ")}` : "matches no existing ref yet"}</span>}</div>
        <div className="field"><label htmlFor="pr-appr">Required approvals</label>
          <Input id="pr-appr" type="number" min={0} max={20} value={rules.required_approvals} onChange={(e) => setRules({ ...rules, required_approvals: Number(e.target.value) || 0 })} /></div>
        <div className="field"><label htmlFor="pr-checks">Required checks</label><Input id="pr-checks" value={checks} onChange={(e) => setChecks(e.target.value)} placeholder="ci/test, ci/lint" /></div>
        {FLAGS.map(([k, label]) => (
          <label key={k} style={{ display: "flex", gap: 8, alignItems: "center" }}>
            <input type="checkbox" checked={rules[k] as boolean} onChange={(e) => setRules({ ...rules, [k]: e.target.checked })} aria-label={label} />{label}
          </label>
        ))}
        <div className="field"><label>What this rule blocks</label>
          {(() => {
            const list = blocks({ ...rules, required_checks: checks.split(",").map((c) => c.trim()).filter(Boolean) }, kind);
            return list.length === 0 ? <span className="hint">Nothing yet. Turn on a restriction above.</span> : <ul aria-label="What this rule blocks" style={{ margin: 0, paddingLeft: 18 }}>{list.map((b) => <li key={b}>{b}</li>)}</ul>;
          })()}
        </div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
