import { useState } from "react";
import { planPipeline, stemOf, type Plan } from "../../lib/pipelines";
import { Button } from "../Button";
import { Dialog } from "../Dialog";
import { Alert } from "../ui/Alert";
import { PlanTree } from "./PlanTree";

/**
 * Editor "Dry run" button: simulates a push to the edited branch against the committed Pipeline file and shows the Job tree in a dialog.
 * (Unsaved edits are not planned; commit first.) Disabled when the file is not a Pipeline file.
 */
export function PipelineDryRun({ owner, repo, path, branch }: { owner: string; repo: string; path: string; branch: string }) {
  const [open, setOpen] = useState(false);
  const [plan, setPlan] = useState<Plan | null>(null);
  const [err, setErr] = useState("");
  const go = async () => {
    setOpen(true); setPlan(null); setErr("");
    try { setPlan(await planPipeline(owner, repo, stemOf(path), { event: "push", ref: branch, inputs: {}, changed_paths: [] }, branch)); }
    catch (e) { setErr(e instanceof Error ? e.message : "Dry run failed"); }
  };
  return (
    <>
      <Button sm onClick={go}>Dry run</Button>
      <Dialog open={open} title="Dry run: push" onClose={() => setOpen(false)} footer={<Button onClick={() => setOpen(false)}>Close</Button>}>
        {!plan && !err && <p className="sub" role="status">Planning…</p>}
        {err && <Alert variant="destructive">{err}</Alert>}
        {plan && <PlanTree plan={plan} />}
      </Dialog>
    </>
  );
}
