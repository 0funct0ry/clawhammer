import { Button } from "../components/Button";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { mmss, useLeaseClock } from "../lib/leaseClock";
import { LEASES } from "../mock/data";

/** Bronze sidebar Lease panel (mockup `.lease`): holder, purpose, live countdown, draining bar and Break Lease. `i` indexes LEASES. */
export function LeaseCard({ i }: { i: number }) {
  const left = useLeaseClock()[i];
  const l = LEASES[i];
  return (
    <div className="lease">
      <div className="row"><b>Leased by</b> <Who k={l.h} /></div>
      <div className="hint" style={{ marginTop: 4 }}>{l.p}, expires in <span data-testid="lease-left">{mmss(left)}</span></div>
      <div className="bar"><i style={{ width: `${(left / l.ttl) * 100}%` }} /></div>
      <div className="row" style={{ marginTop: 8 }}><Button sm onClick={() => toast("Lease broken; recorded in timeline and audit log")}>Break Lease</Button></div>
    </div>
  );
}
