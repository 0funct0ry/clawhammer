import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { Input } from "../components/ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

type Email = { id: string; email: string; verified: boolean; primary: boolean };

/**
 * Settings › Account › Email addresses: the primary address first, then secondary ones with Verify, Make primary and Remove.
 * No mail is sent yet, so adding an address shows its verification token; paste it into Verify (see QUESTIONS.md).
 */
export function EmailsPanel() {
  const [emails, setEmails] = useState<Email[]>([]);
  const [email, setEmail] = useState("");
  const [token, setToken] = useState("");
  const [pending, setPending] = useState("");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ emails: Email[] }>("GET", "/user/emails").then((r) => setEmails(r.emails), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  return (
    <div>
      <div className="list">{emails.map((e) => (
        <div key={e.email}><b>{e.email}</b> {e.primary && <Chip tone="bronze">primary</Chip>} {!e.verified && <Chip>unverified</Chip>}
          {!e.primary && <span className="end">
            {e.verified && <Button sm onClick={() => act(() => api("POST", `/user/emails/${e.id}/primary`), "Primary email changed")}>Make primary</Button>}{" "}
            <Button sm aria-label={`Remove ${e.email}`} onClick={() => act(() => api("DELETE", `/user/emails/${e.id}`), "Email removed")}>Remove</Button></span>}
        </div>
      ))}</div>
      <div className="flex flex-wrap items-center gap-2 p-3">
        <Input aria-label="New email address" type="email" placeholder="you@example.com" value={email} onChange={(e) => setEmail(e.target.value)} className="max-w-64" />
        <Button disabled={!email} onClick={() => act(async () => { const r = await api<{ verification_token: string }>("POST", "/user/emails", { email }); setPending(r.verification_token); setEmail(""); }, "Email added")}>Add email</Button>
      </div>
      {pending && <p className="hint px-3">Verification token: <code>{pending}</code></p>}
      <div className="flex flex-wrap items-center gap-2 p-3">
        <Input aria-label="Verification token" placeholder="Verification token" value={token} onChange={(e) => setToken(e.target.value)} className="max-w-64" />
        <Button disabled={!token} onClick={() => act(async () => { await api("POST", "/user/emails/verify", { token }); setToken(""); setPending(""); }, "Email verified")}>Verify</Button>
      </div>
      <div className="px-3"><FormError message={err} /></div>
    </div>
  );
}
