import { Input } from "../Input";
import { FormRow } from "../ui/FormRow";
import { Switch } from "../ui/Switch";
import { lines, QUOTA_LABELS, TIERS, type PolicyDoc } from "../../lib/policy";

const LISTS: [keyof NonNullable<PolicyDoc["paths"]>, string, string][] = [
  ["allow", "Allowed paths", "Agents in the act tier may change these."],
  ["protected", "Protected paths", "Only through a Pull Request a User approves."],
  ["deny", "Denied paths", "Never writable by an Agent. Deny beats protected beats allow."],
];

/**
 * Form view of an Autonomy Policy: tier, branch and path rules, process requirements, merge and Run rules,
 * quotas and the runaway guard. Controlled: `value` is the effective document and every edit calls `onChange`
 * with the whole updated document. Path and branch lists are one pattern per line. Unmatched paths are
 * protected in the act tier (default-closed).
 */
export function PolicyForm({ value, onChange }: { value: PolicyDoc; onChange: (next: PolicyDoc) => void }) {
  const set = <K extends keyof PolicyDoc>(k: K, v: PolicyDoc[K]) => onChange({ ...value, [k]: v });
  const sub = <K extends "branches" | "paths" | "require" | "merge" | "runs" | "quota" | "runaway">(k: K, patch: Partial<NonNullable<PolicyDoc[K]>>) => set(k, { ...(value[k] ?? {}), ...patch } as PolicyDoc[K]);
  const num = (k: "quota" | "merge" | "runaway", f: string, raw: string) => sub(k, { [f]: Math.max(0, Math.floor(Number(raw) || 0)) } as never);
  const sw = (k: "require" | "merge" | "runs", f: string, label: string, help?: string) => (
    <FormRow label={label} help={help}><Switch label={label} checked={!!(value[k] as Record<string, unknown> | undefined)?.[f]} onChange={(v) => sub(k, { [f]: v } as never)} /></FormRow>
  );
  return (
    <div className="divide-y divide-border">
      <FormRow label="Tier" help="What Agents may do at all.">
        <div className="row" role="radiogroup" aria-label="Tier">
          {TIERS.map((t) => (
            <button key={t.id} type="button" role="radio" aria-checked={value.tier === t.id} title={t.hint} className={`btn sm ${value.tier === t.id ? "pri" : ""}`} onClick={() => set("tier", t.id)}>{t.label}</button>
          ))}
        </div>
      </FormRow>
      <FormRow label="Own branch prefix" help="Suggest-tier Agents may only push below it. {agent} is the Agent's name." htmlFor="p-own">
        <Input id="p-own" value={value.branches?.own_prefix ?? ""} onChange={(e) => sub("branches", { own_prefix: e.target.value })} />
      </FormRow>
      <FormRow label="Branches Agents may push to" help="Act tier, besides their own prefix. One pattern per line." htmlFor="p-push">
        <textarea id="p-push" className="input" rows={3} value={(value.branches?.push_allow ?? []).join("\n")} onChange={(e) => sub("branches", { push_allow: lines(e.target.value) })} />
      </FormRow>
      {LISTS.map(([k, label, help]) => (
        <FormRow key={k} label={label} help={help} htmlFor={`p-${k}`}>
          <textarea id={`p-${k}`} className="input font-mono" rows={4} value={(value.paths?.[k] ?? []).join("\n")} onChange={(e) => sub("paths", { [k]: lines(e.target.value) })} />
        </FormRow>
      ))}
      {sw("require", "human_approval_on_merge", "Human approval on merge", "Agent-authored Pull Requests need a User's approval (always when they touch protected paths).")}
      {sw("require", "generated_by_trailer", "Generated-by trailer")}
      {sw("require", "plan_before_code", "Plan before code")}
      {sw("require", "issue_lease", "Lease on the Issue")}
      {sw("merge", "allowed", "Agents may merge", "Also needs the merge capability.")}
      <FormRow label="Merge strategies" help="Comma-separated: merge, squash, rebase, ff." htmlFor="p-strat">
        <Input id="p-strat" value={(value.merge?.strategies ?? []).join(", ")} onChange={(e) => sub("merge", { strategies: e.target.value.split(",").map((s) => s.trim()).filter(Boolean) })} />
      </FormRow>
      <FormRow label="Max changed lines per merge" help="0 means no limit." htmlFor="p-max">
        <Input id="p-max" type="number" min={0} value={value.merge?.max_changed_lines ?? 0} onChange={(e) => num("merge", "max_changed_lines", e.target.value)} />
      </FormRow>
      {sw("runs", "trigger", "Agents may trigger Runs")}
      {sw("runs", "secrets", "Runs get Secrets", "Never granted below the act tier.")}
      {Object.entries(QUOTA_LABELS).map(([f, label]) => (
        <FormRow key={f} label={label} help={f === "api_calls_per_hour" ? "Quotas: 0 means unlimited." : undefined} htmlFor={`q-${f}`}>
          <Input id={`q-${f}`} type="number" min={0} value={(value.quota as Record<string, number> | undefined)?.[f] ?? 0} onChange={(e) => num("quota", f, e.target.value)} />
        </FormRow>
      ))}
      <FormRow label="Runaway guard" help="Pause the Agent after this many identical Run failures in a row (or three quota hits in an hour)." htmlFor="p-streak">
        <Input id="p-streak" type="number" min={0} value={value.runaway?.same_failure_streak ?? 0} onChange={(e) => num("runaway", "same_failure_streak", e.target.value)} />
      </FormRow>
    </div>
  );
}
