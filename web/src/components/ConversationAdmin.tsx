import { useState } from "react";
import { Button } from "./ui/Button";
import { Dialog } from "./ui/Dialog";
import { DropdownMenu } from "./ui/DropdownMenu";
import { Field } from "./ui/Field";
import { Input } from "./ui/Input";
import { toast } from "./toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Issue } from "../lib/issues";

const REASONS = [["", "No reason"], ["off-topic", "Off-topic"], ["too heated", "Too heated"], ["resolved", "Resolved"], ["spam", "Spam"]] as const;

/**
 * Admin actions at the bottom of the sidebar: Lock / Unlock conversation (with a reason menu), Pin / Unpin (Issues only, at most three),
 * Transfer issue to another Repository (owner/name, Issues only) and Delete issue (typed-confirm, Issues only).
 * Each calls the API under `base` and reports back through `onChanged` (reload) or `onDeleted` / `onTransferred`; failures toast the server's message,
 * so people without the right simply see it refused.
 */
export function ConversationAdmin({ issue, base, onChanged, onDeleted, onTransferred }: { issue: Issue; base: string; onChanged: () => void; onDeleted: () => void; onTransferred: (to: string, n: number) => void }) {
  const [transfer, setTransfer] = useState(false);
  const [to, setTo] = useState("");
  const [del, setDel] = useState(false);
  const isIssue = issue.kind === "issue";
  const run = async (fn: () => Promise<unknown>, ok: string) => { try { await fn(); toast(ok); onChanged(); } catch (e) { toast(errorText(e), "error"); } };
  const link = "block w-full cursor-pointer rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-accent";
  return (
    <section className="py-3">
      {issue.locked
        ? <button type="button" className={link} onClick={() => run(() => api("DELETE", `${base}/lock`), "Conversation unlocked")}>Unlock conversation</button>
        : <DropdownMenu label="Lock conversation" trigger="Lock conversation" triggerClassName={link}
            items={REASONS.map(([v, l]) => ({ label: l, onSelect: () => void run(() => api("PUT", `${base}/lock`, { reason: v }), "Conversation locked") }))} />}
      {isIssue && <button type="button" className={link} onClick={() => run(() => api(issue.pinned ? "DELETE" : "PUT", `${base}/pin`), issue.pinned ? "Unpinned" : "Pinned")}>{issue.pinned ? "Unpin issue" : "Pin issue"}</button>}
      {isIssue && <button type="button" className={link} onClick={() => { setTo(""); setTransfer(true); }}>Transfer issue</button>}
      {isIssue && <button type="button" className={`${link} text-destructive`} onClick={() => setDel(true)}>Delete issue</button>}
      <Dialog open={transfer} title="Transfer issue" description="Moves this Issue to another Repository you can write to. It gets a new number there and loses its Milestone; labels with the same name are kept."
        onClose={() => setTransfer(false)} footer={<><Button variant="outline" onClick={() => setTransfer(false)}>Cancel</Button>
          <Button disabled={!/^[^/\s]+\/[^/\s]+$/.test(to)} onClick={async () => { try { const r = await api<Issue>("POST", `${base}/transfer`, { to }); setTransfer(false); onTransferred(to, r.number); } catch (e) { toast(errorText(e), "error"); } }}>Transfer</Button></>}>
        <Field label="Destination Repository" help="owner/name"><Input value={to} onChange={(e) => setTo(e.target.value)} autoFocus /></Field>
      </Dialog>
      <Dialog open={del} title="Delete issue" description="This permanently deletes the Issue, its comments and reactions. It cannot be undone." confirmName={`${issue.owner}/${issue.repo}#${issue.number}`} confirmLabel="Delete issue"
        onClose={() => setDel(false)} onConfirm={async () => { try { await api("DELETE", base); setDel(false); toast("Issue deleted"); onDeleted(); } catch (e) { toast(errorText(e), "error"); } }} />
    </section>
  );
}
