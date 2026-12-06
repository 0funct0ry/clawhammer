import { useState } from "react";
import { api, ApiError } from "../lib/api";
import { leasesApi, targetLabel, type Lease } from "../lib/leases";
import { Button } from "./Button";
import { Dialog } from "./Dialog";

/**
 * Confirmation to break another Principal's Lease (Repository admins and the holder's Sponsor). Explains that the
 * holder loses the lock immediately and that the break is recorded in the Issue timeline and audit log. A refusal
 * from the server (not an admin or Sponsor) is shown inline. `onBroken` runs after success.
 */
export function BreakLeaseDialog({ owner, repo, lease, onClose, onBroken }: { owner: string; repo: string; lease: Lease | null; onClose: () => void; onBroken: () => void }) {
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  if (!lease) return null;
  const go = async () => {
    setBusy(true);
    setErr("");
    try {
      await api("POST", `${leasesApi(owner, repo)}/${lease.id}/break`);
      onBroken();
      onClose();
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Could not break the Lease.");
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open title="Break Lease" onClose={onClose} footer={<><Button onClick={onClose}>Cancel</Button><Button variant="pri" disabled={busy} onClick={go}>Break Lease</Button></>}>
      <p>@{lease.holder} holds <code>{targetLabel(lease)}</code>. Breaking the Lease releases it now; @{lease.holder} loses the lock and anyone else can claim it. The break is recorded in the Issue timeline and the audit log.</p>
      {err && <p role="alert" className="text-destructive">{err}</p>}
    </Dialog>
  );
}
