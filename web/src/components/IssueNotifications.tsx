import { useEffect, useState } from "react";
import { AvatarStack } from "./ui/AvatarStack";
import { Button } from "./ui/Button";
import { toast } from "./toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Subscription } from "../lib/issues";

/**
 * "Notifications" and participants blocks of the sidebar. Loads `GET {base}/subscription`, shows a Subscribe / Unsubscribe button
 * (PUT / DELETE on the same path) and the participants (author, commenters, assignees) as an avatar stack with a count.
 * Signed-out viewers only see the participants. `rev` re-loads after the thread changes.
 */
export function IssueNotifications({ base, signedIn, rev = 0 }: { base: string; signedIn: boolean; rev?: string | number }) {
  const [sub, setSub] = useState<Subscription | null>(null);
  useEffect(() => { api<Subscription>("GET", `${base}/subscription`).then(setSub).catch(() => setSub(null)); }, [base, rev]);
  const flip = async () => {
    if (!sub) return;
    try { setSub(await api<Subscription>(sub.subscribed ? "DELETE" : "PUT", `${base}/subscription`)); }
    catch (e) { toast(errorText(e), "error"); }
  };
  return (
    <>
      <section className="border-b border-border-subtle py-3">
        <h5 className="m-0 mb-1.5 text-xs font-semibold text-muted-foreground">Notifications</h5>
        {signedIn ? <Button size="sm" variant="outline" className="w-full" onClick={flip}>{sub?.subscribed ? "Unsubscribe" : "Subscribe"}</Button> : <span className="text-xs text-muted-foreground">Sign in to subscribe.</span>}
        {sub && <p className="mb-0 mt-1.5 text-xs text-muted-foreground">{sub.subscribed ? "You’re receiving notifications for this thread." : "You’re not receiving notifications."}</p>}
      </section>
      <section className="border-b border-border-subtle py-3">
        <h5 className="m-0 mb-1.5 text-xs font-semibold text-muted-foreground">{sub?.participants.length ?? 0} participants</h5>
        {sub && <AvatarStack people={sub.participants.map((p) => ({ name: p.slug, kind: p.kind === "agent" ? "agent" : "user" }))} max={8} />}
      </section>
    </>
  );
}
