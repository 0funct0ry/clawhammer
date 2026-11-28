import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { answerTransfer, type Transfer } from "../lib/lifecycle";
import { Link } from "../router/Link";

/** `/-/transfers`: Repository transfer requests addressed to you or to Organizations you can create Repositories in, with Accept and Reject. Requests expire after 7 days. */
export function Transfers() {
  const [rows, setRows] = useState<Transfer[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ transfers: Transfer[] }>("GET", "/user/transfers").then((d) => setRows(d.transfers), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const answer = (t: Transfer, a: "accept" | "reject") => {
    const [o, n] = t.repo.split("/");
    answerTransfer(o, n, a).then(() => { toast(a === "accept" ? `Accepted ${t.repo}` : "Rejected"); return load(); }, (e) => setErr(errorText(e)));
  };
  return (
    <div className="page">
      <h1>Transfer requests</h1>
      <FormError message={err} />
      <Box title="Waiting for you" right={rows?.length}>
        {rows && rows.length === 0 ? <EmptyState title="No transfer requests" hint="When someone offers you a Repository it appears here." /> : rows?.map((t) => (
          <div key={t.id} className="flex items-center justify-between gap-3 border-b border-border px-4 py-3 last:border-0">
            <div><Link to={`/${t.repo}`}>{t.repo}</Link> <span className="text-[13px] text-muted-foreground">to {t.to}{t.new_name ? ` as ${t.new_name}` : ""}, expires {new Date(t.expires_at).toLocaleDateString()}</span></div>
            <div className="flex gap-2"><Button variant="pri" onClick={() => answer(t, "accept")}>Accept</Button><Button onClick={() => answer(t, "reject")}>Reject</Button></div>
          </div>
        ))}
      </Box>
    </div>
  );
}
