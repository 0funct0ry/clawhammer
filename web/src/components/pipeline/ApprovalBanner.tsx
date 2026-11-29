import { Alert } from "../ui/Alert";
import { Button } from "../ui/Button";

/** Banner for a fork pull request Run that waits for someone with write access: "Approve and run" releases it (Cancel on the Run rejects it). Renders nothing otherwise. */
export function ApprovalBanner({ approval, canWrite, onApprove }: { approval: string; canWrite: boolean; onApprove: () => void }) {
  if (approval !== "required") return null;
  return (
    <Alert variant="warning" title="This Run is waiting for approval">
      <p className="m-0">It was started by a fork pull request, so nothing runs until a maintainer has looked at the changes.</p>
      {canWrite && <div className="mt-2"><Button size="sm" onClick={onApprove}>Approve and run</Button></div>}
    </Alert>
  );
}
