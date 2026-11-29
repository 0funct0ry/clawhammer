import { useState } from "react";
import { toast } from "../toastBus";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { DropdownMenu } from "../ui/DropdownMenu";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { isLive, type RunJson } from "../../lib/runs";
import { useNavigate } from "../../router/hooks";

/**
 * Cancel (live Runs) and Re-run ▾ (completed Runs: all Jobs, or only the failed ones), each behind a Tailwind confirm dialog.
 * A re-run creates a new Run and navigates to it; a cancel refreshes the page through `onChange`. Renders nothing for readers.
 */
export function RunActions({ owner, repo, run, canWrite, onChange }: { owner: string; repo: string; run: RunJson; canWrite: boolean; onChange: () => void }) {
  const [ask, setAsk] = useState<"cancel" | "all" | "failed" | null>(null);
  const [busy, setBusy] = useState(false);
  const go = useNavigate();
  if (!canWrite) return null;
  const base = `/repos/${owner}/${repo}/runs/${run.number}`;
  const confirm = async () => {
    setBusy(true);
    try {
      if (ask === "cancel") { await api("POST", `${base}/cancel`); toast("Run cancelled"); onChange(); }
      else { const n = await api<RunJson>("POST", `${base}/rerun`, { failed_only: ask === "failed" }); toast(`Started Run #${n.number}`); go(`/${owner}/${repo}/runs/${n.number}`); }
      setAsk(null);
    } catch (e) { toast(errorText(e), "error"); } finally { setBusy(false); }
  };
  const text = { cancel: ["Cancel this Run?", "Running Jobs are stopped and queued Jobs never start."], all: ["Re-run all Jobs?", "A new Run starts from the same commit and Pipeline."],
    failed: ["Re-run failed Jobs?", "A new Run starts; Jobs that passed are reused and only the rest run again."] }[ask ?? "cancel"];
  return (
    <>
      <div className="flex items-center gap-2">
        {isLive(run.status) && run.approval !== "required" && <Button variant="outline" onClick={() => setAsk("cancel")}>Cancel</Button>}
        {isLive(run.status) && run.approval === "required" && <Button variant="outline" onClick={() => setAsk("cancel")}>Reject</Button>}
        {!isLive(run.status) && run.approval !== "required" && (
          <DropdownMenu label="Re-run" triggerClassName="h-8 rounded-md border border-input bg-card px-3 text-[13px] hover:bg-accent" trigger={<>Re-run <span aria-hidden>▾</span></>}
            items={[{ label: "Re-run all Jobs", onSelect: () => setAsk("all") }, { label: "Re-run failed Jobs", disabled: run.conclusion === "success", onSelect: () => setAsk("failed") }]} />
        )}
      </div>
      <Dialog open={ask !== null} title={text[0]} description={text[1]} onClose={() => !busy && setAsk(null)}
        footer={<><Button variant="outline" disabled={busy} onClick={() => setAsk(null)}>Keep as is</Button><Button disabled={busy} variant={ask === "cancel" ? "destructive" : "default"} onClick={confirm}>{ask === "cancel" ? "Cancel Run" : "Start new Run"}</Button></>} />
    </>
  );
}
