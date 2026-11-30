import { useState } from "react";
import { Alert } from "../ui/Alert";
import { Button } from "../ui/Button";
import { ApproveRunDialog } from "./ApproveRunDialog";

/** Banner for a fork pull request Run that waits for someone with write access: "Approve and run" releases it (Cancel on the Run rejects it). Renders nothing otherwise. */
export function ApprovalBanner({ approval, canWrite, onApprove }: { approval: string; canWrite: boolean; onApprove: () => void }) {
  const [confirming, setConfirming] = useState(false);
  if (approval !== "required") return null;
  return (
    <Alert variant="warning" title="This Run is waiting for approval">
      <p className="m-0">It was started by a fork pull request, so nothing runs until a maintainer has looked at the changes.</p>
      {canWrite && <div className="mt-2"><Button size="sm" onClick={() => setConfirming(true)}>Approve and run</Button></div>}
      <ApproveRunDialog open={confirming} onClose={() => setConfirming(false)} onConfirm={() => { setConfirming(false); onApprove(); }} />
    </Alert>
  );
}
