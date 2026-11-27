import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

type Session = { id: string; ua: string; ip: string; created_at: string; expires_at: string };

/** Settings › Password and 2FA › Sessions: every active session with browser, address and start time; "This session" is marked and cannot be revoked here (use Sign out). */
export function SessionsPanel() {
  const [data, setData] = useState<{ sessions: Session[]; current: string } | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ sessions: Session[]; current: string }>("GET", "/user/sessions").then(setData, (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const revoke = async (id: string) => { setErr(""); try { await api("DELETE", `/user/sessions/${id}`); toast("Session revoked"); await load(); } catch (e) { setErr(errorText(e)); } };
  return (
    <div>
      <div className="px-3"><FormError message={err} /></div>
      {data && data.sessions.length === 0 && <EmptyState title="No active sessions" hint="" />}
      <div className="list">{(data?.sessions ?? []).map((s) => (
        <div key={s.id}><span>{s.ua || "Unknown browser"}</span> <span className="hint">{s.ip} · since {new Date(s.created_at).toLocaleString()}</span>
          <span className="end">{s.id === data?.current ? <Chip tone="bronze">This session</Chip> : <Button sm aria-label={`Revoke session from ${s.ip || "unknown"}`} onClick={() => revoke(s.id)}>Revoke</Button>}</span></div>
      ))}</div>
    </div>
  );
}
