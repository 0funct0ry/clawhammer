import { useEffect, useRef, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Button } from "../components/ui/Button";
import { IssueCommentCard } from "../components/IssueCommentCard";
import { ConversationAdmin } from "../components/ConversationAdmin";
import { IssueNotifications } from "../components/IssueNotifications";
import { IssueSidebar } from "../components/IssueSidebar";
import { MarkdownEditor } from "../components/MarkdownEditor";
import { MergeBox } from "../components/MergeBox";
import { ReviewersPanel } from "../components/ReviewersPanel";
import { TimelineEvent } from "../components/TimelineEvent";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type IssueDoc, type Person } from "../lib/issues";
import { pullState, type PullStatus } from "../lib/pulls";
import type { ReviewOverview } from "../lib/reviews";
import { useKey } from "../lib/useKey";
import type { User } from "../lib/session";

/**
 * Conversation tab of a Pull Request: description, timeline (comments plus push, merge, label and
 * assignment events including reviews), the merge box, a composer with Close/Reopen, and the sidebar with
 * Reviewers (verdicts, requests, re-request) and CODEOWNERS plus labels and assignees.
 * Comments, reactions and labels reuse the Issue endpoints (a Pull Request is an Issue of kind "pr");
 * `onChange` asks the page to reload after any mutation. Key `r` focuses the composer.
 */
export function PullConversation({ owner, repo, doc, status, user, overview, onChange }: {
  owner: string; repo: string; doc: IssueDoc; status: PullStatus | undefined; user: User | undefined; overview?: ReviewOverview; onChange: () => void;
}) {
  const [people, setPeople] = useState<Person[]>([]);
  useEffect(() => {
    if (user) api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals.filter((p) => p.slug !== doc.author.slug))).catch(() => {});
  }, [user, doc.author.slug]);
  const [reply, setReply] = useState("");
  const composer = useRef<HTMLTextAreaElement | null>(null);
  const issues = `${issuesApi(owner, repo)}/issues/${doc.number}`;
  const pulls = `${issuesApi(owner, repo)}/pulls/${doc.number}`;
  const st = pullState(doc);
  useKey("r", () => composer.current?.focus(), !!user);
  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    try { await fn(); if (ok) toast(ok); onChange(); } catch (e) { toast(errorText(e), "error"); }
  };
  const mine = (slug: string) => user?.username === slug;
  const roleOf = (c: { author: { slug: string; kind: string } }) => (c.author.kind === "agent" ? "Agent" : c.author.slug === owner ? "Owner" : c.author.slug === doc.author.slug ? "Author" : undefined);
  const quote = (body: string) => { setReply((r) => `${r ? `${r}\n\n` : ""}${body.split("\n").map((l) => `> ${l}`).join("\n")}\n\n`); composer.current?.focus(); };
  const react = (emoji: string, commentId?: string) => run(() => api("POST", `${issues}/reactions`, { emoji, comment_id: commentId ?? "" }));
  const send = () => reply.trim() && run(async () => { await api("POST", `${issues}/comments`, { body: reply }); setReply(""); }, "Comment added");
  return (
    <div className="grid2">
      <div>
        <div className="tl">
        <IssueCommentCard role={roleOf(doc)} anchor="pull-body" onQuote={user ? quote : undefined} author={doc.author.slug} createdAt={doc.created_at} bodyHtml={doc.body_html} body={doc.body} reactions={doc.reactions ?? []} canEdit={!!user && mine(doc.author.slug)} signedIn={!!user}
          owner={owner} repo={repo} onReact={(e) => react(e)} onSave={(b) => run(() => api("PATCH", pulls, { body: b }), "Saved")} />
          {doc.comments.map((c) => c.kind === "event" ? <TimelineEvent key={c.id} c={c} /> : (
            <IssueCommentCard key={c.id} role={roleOf(c)} anchor={`comment-${c.id}`} onQuote={user ? quote : undefined} author={c.author.slug} createdAt={c.created_at} editedAt={c.edited_at} bodyHtml={c.body_html} body={c.body} reactions={c.reactions ?? []}
              canEdit={!!user && mine(c.author.slug)} signedIn={!!user} owner={owner} repo={repo} onReact={(e) => react(e, c.id)}
              onSave={(b) => run(() => api("PATCH", `${issues}/comments/${c.id}`, { body: b }), "Saved")} onDelete={() => run(() => api("DELETE", `${issues}/comments/${c.id}`), "Comment deleted")} />
          ))}
        </div>
        {status && <MergeBox owner={owner} repo={repo} base={pulls} issue={doc} status={status} signedIn={!!user} onMerged={onChange} onReady={() => run(() => api("PATCH", pulls, { draft: false }), "Ready for review")} />}
        {user ? (
          <div className="cmt mt-4"><div className="cmt-av"><Avatar who={user.username} size={32} /></div><div className="comment"><div className="hd"><b>Write a comment</b></div><div className="bd">
            <MarkdownEditor label="Comment" value={reply} onChange={setReply} owner={owner} repo={repo} rows={4} placeholder="Markdown supported. ⌘Enter to comment." onSubmit={send} inputRef={composer} />
            <div className="mt-2 flex justify-end gap-2">
              {st === "open" || st === "draft"
                ? <Button variant="outline" onClick={() => run(() => api("PATCH", pulls, { state: "closed" }), "Closed")}>Close Pull Request</Button>
                : st === "closed" ? <Button variant="outline" onClick={() => run(() => api("PATCH", pulls, { state: "open" }), "Reopened")}>Reopen</Button> : null}
              <Button disabled={!reply.trim()} onClick={send}>Comment</Button>
            </div>
          </div></div></div>
        ) : <p className="hint">Sign in to comment.</p>}
      </div>
      <IssueSidebar issue={doc} owner={owner} repo={repo} signedIn={!!user} onPatch={(p) => run(() => api("PATCH", issues, p))}
        extra={overview && (
          <ReviewersPanel overview={overview} people={people} canRequest={!!user && (mine(doc.author.slug) || !!status?.requirements.some((r) => r.code === "pull.write_access" && r.met))}
            onRequest={(slug) => run(() => api("POST", `${pulls}/reviewers`, { reviewers: [slug] }), `Review requested from ${slug}`)}
            onRemove={(slug) => run(() => api("DELETE", `${pulls}/reviewers/${slug}`))} />
        )}>
        <IssueNotifications base={issues} signedIn={!!user} rev={doc.updated_at} />
        {user && <ConversationAdmin issue={doc} base={issues} onChanged={onChange} onDeleted={onChange} onTransferred={onChange} />}
      </IssueSidebar>
    </div>
  );
}
