import { useState } from "react";
import { useShowAgents } from "../lib/agentFeatures";
import { api, ApiError } from "../lib/api";
import { isActive, leasesApi } from "../lib/leases";
import { useLeases } from "../lib/useLeases";
import { useNow } from "../lib/useNow";
import { useUser } from "../lib/session";
import { Button } from "./Button";
import { BreakLeaseDialog } from "./BreakLeaseDialog";
import { LeaseChip } from "./LeaseChip";
import { SidebarSection } from "./SidebarSection";
import { toast } from "./toastBus";

/**
 * "Lease" section of the Issue sidebar. Shows who holds the Issue (chip with countdown, updating live) and lets a
 * signed-in Principal claim it (default TTL), or the holder release it. A User who is not the holder sees "Break…",
 * which opens the confirmation dialog (the server allows admins and the holder's Sponsor only).
 */
export function LeaseClaimPanel({ owner, repo, number }: { owner: string; repo: string; number: number }) {
  const [agents] = useShowAgents();
  const user = useUser();
  const { leases, reload } = useLeases(owner, repo);
  const now = useNow(5000);
  const [breaking, setBreaking] = useState(false);
  const held = leases.find((l) => l.target_kind === "issue" && l.target === String(number) && isActive(l, now));
  const mine = !!held && held.holder === user?.username;
  if (!agents) return null;
  const act = async (fn: () => Promise<unknown>, ok: string) => {
    try { await fn(); toast(ok); reload(); } catch (e) { toast(e instanceof ApiError ? e.message : "Lease change failed", "error"); }
  };
  return (
    <SidebarSection title="Lease">
      {held ? <div className="grid gap-2"><LeaseChip lease={held} />
        {held.purpose && <span className="hint">{held.purpose}</span>}
        {mine && <Button sm onClick={() => act(() => api("DELETE", `${leasesApi(owner, repo)}/${held.id}`), "Lease released")}>Release Lease</Button>}
        {user && !mine && <Button sm onClick={() => setBreaking(true)}>Break Lease…</Button>}
      </div> : <div className="grid gap-2"><span className="text-muted-foreground">Not leased</span>
        {user && <Button sm onClick={() => act(() => api("POST", leasesApi(owner, repo), { kind: "issue", target: String(number) }), "Lease claimed")}>Claim Lease</Button>}
      </div>}
      <BreakLeaseDialog owner={owner} repo={repo} lease={breaking ? held ?? null : null} onClose={() => setBreaking(false)} onBroken={reload} />
    </SidebarSection>
  );
}
