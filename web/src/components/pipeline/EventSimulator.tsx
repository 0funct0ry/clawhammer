import { useState } from "react";
import { ApiError } from "../../lib/api";
import { planPipeline, type Plan } from "../../lib/pipelines";
import { Button } from "../Button";
import { Input } from "../Input";
import { Select } from "../ui/Select";
import { Alert } from "../ui/Alert";
import { PlanTree } from "./PlanTree";

const EVENTS = ["push", "pull_request", "manual", "schedule", "webhook", "agent"].map((e) => ({ value: e, label: e }));

/**
 * Event simulator: pick an event kind, a ref (for pull_request the base branch; `refs/tags/v1` for tags), manual inputs as
 * `key=value` lines and changed paths, then Simulate calls POST …/pipelines/{stem}/plan and shows the planned Job tree.
 * `onPlan` hands the plan to the Graph tab so it can highlight which Jobs would run. Nothing executes.
 */
export function EventSimulator({ owner, repo, stem, defaultRef, onPlan }: { owner: string; repo: string; stem: string; defaultRef: string; onPlan?: (p: Plan | null) => void }) {
  const [event, setEvent] = useState("push");
  const [ref, setRef] = useState(defaultRef);
  const [inputs, setInputs] = useState("");
  const [paths, setPaths] = useState("");
  const [plan, setPlan] = useState<Plan | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const run = async () => {
    setBusy(true); setErr("");
    const kv: Record<string, string> = {};
    for (const l of inputs.split("\n")) { const i = l.indexOf("="); if (i > 0) kv[l.slice(0, i).trim()] = l.slice(i + 1).trim(); }
    try {
      const p = await planPipeline(owner, repo, stem, { event, ref, inputs: kv, changed_paths: paths.split("\n").map((s) => s.trim()).filter(Boolean) });
      setPlan(p); onPlan?.(p);
    } catch (e) {
      setPlan(null); onPlan?.(null);
      setErr(e instanceof ApiError || e instanceof Error ? e.message : "Simulation failed");
    } finally { setBusy(false); }
  };
  return (
    <section aria-label="Event simulator" className="mt-4">
      <h3 className="h2">Event simulator</h3>
      <div className="mb-2 flex flex-wrap items-center gap-2">
        <Select label="Event" value={event} onChange={setEvent} options={EVENTS} />
        <Input aria-label="Ref" className="max-w-xs font-mono" value={ref} onChange={(e) => setRef(e.target.value)} placeholder="main or refs/tags/v1.0" />
        <Button variant="pri" disabled={busy} onClick={run}>{busy ? "Simulating…" : "Simulate"}</Button>
      </div>
      <div className="mb-3 grid gap-2 sm:grid-cols-2">
        <textarea aria-label="Manual inputs" className="input font-mono text-xs" rows={3} value={inputs} onChange={(e) => setInputs(e.target.value)} placeholder={"race=true\none key=value per line"} />
        <textarea aria-label="Changed paths" className="input font-mono text-xs" rows={3} value={paths} onChange={(e) => setPaths(e.target.value)} placeholder={"docs/a.md\nchanged files for path filters"} />
      </div>
      {err && <Alert variant="destructive">{err}</Alert>}
      {plan && <PlanTree plan={plan} />}
    </section>
  );
}
