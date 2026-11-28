import { useEffect, useState } from "react";
import { pendingTransfer, cancelTransfer, type Transfer } from "../../lib/lifecycle";
import { useUser } from "../../lib/session";
import { Button } from "../ui/Button";
import { toast } from "../toastBus";
import { Alert } from "../ui/Alert";

/**
 * Banner for Repository admins while a transfer request is pending: "Transfer to X pending" with a Cancel button. It asks
 * GET /repos/{o}/{r}/transfer, which answers 404 to anyone who is not an admin or the target, so nothing shows for them.
 * The Repository stays fully usable while pending.
 */
export function PendingTransferBanner({ owner, repo }: { owner: string; repo: string }) {
  const user = useUser();
  const [t, setT] = useState<Transfer | null>(null);
  useEffect(() => { if (user) pendingTransfer(owner, repo).then((r) => setT(r.transfer), () => setT(null)); }, [owner, repo, user]);
  if (!t) return null;
  return (
    <div className="mb-3"><Alert variant="info" title={`Transfer to ${t.to} pending`}>
      <span className="flex items-center gap-3">It moves when {t.to} accepts, or expires on {new Date(t.expires_at).toLocaleDateString()}.
        <Button size="sm" variant="outline" onClick={() => cancelTransfer(owner, repo).then(() => { setT(null); toast("Transfer cancelled"); }, () => toast("Could not cancel"))}>Cancel transfer</Button></span>
    </Alert></div>
  );
}
