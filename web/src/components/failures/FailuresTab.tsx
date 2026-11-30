import { useMemo, useState } from "react";
import { FailureItem } from "./FailureItem";
import { DropdownMenu } from "../ui/DropdownMenu";
import { flatten, groupByFile, isNew, type RunBundle } from "../../lib/failures";

/**
 * The Run page Failures tab: findings grouped by file (most errors first, "Other" for findings without a path),
 * a "Show only new" toggle, a Job filter menu and a copyable bundle URL. The summary line is an `aria-live` region.
 */
export function FailuresTab({ bundle, owner, repo }: { bundle: RunBundle; owner: string; repo: string }) {
  const [onlyNew, setOnlyNew] = useState(false);
  const [job, setJob] = useState("");
  const [copied, setCopied] = useState(false);
  const n = bundle.run.number;
  const shown = useMemo(() => flatten(bundle).filter((f) => (!job || f.jobKey === job) && (!onlyNew || isNew(f, n))), [bundle, job, onlyNew, n]);
  const groups = groupByFile(shown);
  const url = `${window.location.origin}/api/v1/repos/${owner}/${repo}/runs/${n}/failures`;
  const keys = [...new Set(bundle.jobs.filter((j) => j.failures.length).map((j) => j.key))];
  return (
    <div>
      <div className="flex flex-wrap items-center gap-2 border-b border-border px-3 py-2 text-xs">
        <span aria-live="polite">{shown.length} {shown.length === 1 ? "finding" : "findings"}</span>
        <span className="flex-1" />
        <button type="button" aria-pressed={onlyNew} onClick={() => setOnlyNew((v) => !v)} className="rounded border border-border px-2 py-0.5 aria-pressed:bg-accent">Show only new</button>
        <DropdownMenu label="Filter by Job" trigger={<>{job || "All Jobs"} ▾</>} triggerClassName="rounded border border-border px-2 py-0.5"
          items={[{ label: "All Jobs", checked: job === "", onSelect: () => setJob("") }, ...keys.map((k) => ({ label: k, checked: job === k, onSelect: () => setJob(k) }))]} />
        <button type="button" onClick={() => { void navigator.clipboard?.writeText(url); setCopied(true); }} className="rounded border border-border px-2 py-0.5">{copied ? "Copied" : "Copy JSON URL"}</button>
      </div>
      {bundle.partial && <p role="status" className="m-0 border-b border-border px-3 py-2 text-xs">This Run is still running: findings of unfinished Jobs are not shown yet.</p>}
      {groups.length === 0 && <p className="m-0 p-3 text-[13px]">No findings{onlyNew ? " that are new in this Run" : ""}.</p>}
      {groups.map((g) => (
        <section key={g.path || "other"} aria-label={g.path || "Other"}>
          <h3 className="m-0 bg-muted px-3 py-1.5 text-xs font-semibold">{g.path || "Other"} <span className="font-normal text-muted-foreground">({g.items.length})</span></h3>
          <ul className="m-0 list-none p-0">{g.items.map((f) => <FailureItem key={`${f.jobId}:${f.fingerprint}`} f={f} runNumber={n} owner={owner} repo={repo} sha={bundle.run.sha} />)}</ul>
        </section>
      ))}
    </div>
  );
}
