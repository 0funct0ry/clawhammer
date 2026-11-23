import { useState } from "react";
import { MarkdownEditor } from "./MarkdownEditor";
import { Button } from "./ui/Button";
import { Popover } from "./ui/Popover";
import type { ReviewState } from "../lib/reviews";

export type Verdict = Exclude<ReviewState, "pending" | "dismissed">;

/**
 * The "Review changes" popover on the Files changed toolbar: a Markdown summary and three submit buttons — Comment, Approve, Request changes.
 * Approve and Request changes are disabled for the author of the Pull Request (`own`); Comment and Request changes need a summary or at least one
 * pending inline comment (`pending`, shown in the trigger and the hint). `onSubmit` receives the verdict and summary and may reject to keep the popover open.
 */
export function ReviewPopover({ owner, repo, pending, own, onSubmit }: { owner: string; repo: string; pending: number; own: boolean; onSubmit: (state: Verdict, body: string) => Promise<void> }) {
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);
  const go = async (state: Verdict, close: () => void) => {
    setBusy(true);
    try { await onSubmit(state, body); setBody(""); close(); } catch { /* the page reports the error; keep the popover open */ } finally { setBusy(false); }
  };
  const needsText = !body.trim() && pending === 0;
  return (
    <Popover label="Review changes" align="end" triggerClassName="h-7 rounded-md bg-primary px-2.5 text-xs font-semibold text-primary-foreground hover:bg-primary-hover"
      trigger={<>Review changes{pending > 0 ? ` (${pending})` : ""}</>}>
      {(close) => (
        <div className="grid w-[min(420px,calc(100vw-48px))] gap-2">
          <b className="text-[13px]">Finish your review</b>
          <p className="m-0 text-xs text-muted-foreground">{pending} pending comment{pending === 1 ? "" : "s"} will be published.</p>
          <MarkdownEditor label="Review summary" value={body} onChange={setBody} owner={owner} repo={repo} rows={4} placeholder="Leave a summary (optional)" />
          {own && <p className="m-0 text-xs text-muted-foreground">You cannot approve or request changes on your own Pull Request.</p>}
          <div className="flex flex-wrap justify-end gap-2">
            <Button size="sm" variant="outline" disabled={busy || needsText} onClick={() => void go("commented", close)}>Comment</Button>
            <Button size="sm" variant="success" disabled={busy || own} onClick={() => void go("approved", close)}>Approve</Button>
            <Button size="sm" variant="destructive" disabled={busy || own || needsText} onClick={() => void go("changes_requested", close)}>Request changes</Button>
          </div>
        </div>
      )}
    </Popover>
  );
}
