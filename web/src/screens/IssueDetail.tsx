import { useRef, useState } from "react";
import { Avatar } from "../components/Avatar";
import { ConversationAdmin } from "../components/ConversationAdmin";
import { IssueCommentCard } from "../components/IssueCommentCard";
import { LeaseClaimPanel } from "../components/LeaseClaimPanel";
import { PlanPanel } from "../components/PlanPanel";
import { IssueNotifications } from "../components/IssueNotifications";
import { IssueSidebar } from "../components/IssueSidebar";
import { MarkdownEditor } from "../components/MarkdownEditor";
import { TimelineEvent } from "../components/TimelineEvent";
import { Alert } from "../components/ui/Alert";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { Input } from "../components/ui/Input";
import { StateBadge } from "../components/ui/StateBadge";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { ago } from "../lib/browse";
import { errorText } from "../lib/errorText";
import { issuesApi, type IssueComment, type IssueDoc } from "../lib/issues";
import { NewActivityPill } from "../components/NewActivityPill";
import { useLiveActivity } from "../lib/useLiveActivity";
import { useKey } from "../lib/useKey";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { NotFound } from "./NotFound";
import { RepoGate } from "./RepoGate";

/**
 * Issue page (mockup "Issue #42"): title row with Edit and New Issue, state badge and meta, the timeline (comments with role badges
 * Author/Owner/Agent and a kebab menu, coloured events, reactions), the comment box with "Close Issue" beside Comment, and the Gitea-order
 * sidebar (Assignees, Labels, Milestone, Development with gear pickers; Notifications, participants and Lock/Pin/Transfer/Delete).
 * A locked conversation shows a banner. Keys: `e` edit title, `r` reply, ⌘Enter submit.
 */
export function IssueDetail({ owner, repo, n }: { owner: string; repo: string; n: number }) {
  return (
    <RepoGate owner={owner} repo={repo}>
      {(d) => <DetailBody owner={owner} repo={repo} n={n} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function DetailBody({ owner, repo, n, visibility }: { owner: string; repo: string; n: number; visibility: string }) {
  const user = useUser();
  const nav = useNavigate();
  const [rev, setRev] = useState(0);
  const base = `${issuesApi(owner, repo)}/issues/${n}`;
  const s = useApiGet<IssueDoc>(`${base}?r=${rev}`);
  const [reply, setReply] = useState("");
  const [editTitle, setEditTitle] = useState<string | null>(null);
  const composer = useRef<HTMLTextAreaElement | null>(null);
  const refresh = () => setRev((r) => r + 1);
  const live = useLiveActivity({ types: ["issue.*", "comment.*"], repo: `${owner}/${repo}` }, refresh, (e) => e.data.number === n);
  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    try { await fn(); if (ok) toast(ok); refresh(); } catch (e) { toast(errorText(e), "error"); }
  };
  useKey("e", () => s.data && user && setEditTitle(s.data.title), !!user);
  useKey("r", () => composer.current?.focus(), !!user);

  if (s.loading && !s.data) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.error?.status === 404) return <NotFound />;
  if (s.error || !s.data) return <div className="page"><p className="sub" role="alert">{s.error?.message ?? "Could not load this Issue."}</p></div>;
  const i = { ...s.data, owner, repo };
  const patch = (p: Record<string, unknown>, ok?: string) => run(() => api("PATCH", base, p), ok);
  const react = (emoji: string, commentId?: string) => run(() => api("POST", `${base}/reactions`, { emoji, comment_id: commentId ?? "" }));
  const send = () => reply.trim() && run(async () => { await api("POST", `${base}/comments`, { body: reply }); setReply(""); }, "Comment added");
  const mine = (slug: string) => user?.username === slug;
  const roleOf = (c: { author: { slug: string; kind: string } }) => (c.author.kind === "agent" ? "Agent" : c.author.slug === owner ? "Owner" : c.author.slug === i.author.slug ? "Author" : undefined);
  const quote = (body: string) => { setReply((r) => `${r ? `${r}\n\n` : ""}${body.split("\n").map((l) => `> ${l}`).join("\n")}\n\n`); composer.current?.focus(); };
  const reference = () => nav(`/${owner}/${repo}/issues/new?title=${encodeURIComponent(`Follow-up to #${i.number}`)}&body=${encodeURIComponent(`Related to ${owner}/${repo}#${i.number}\n\n`)}`);
  const reason = i.state_reason === "not_planned" ? " as not planned" : i.state_reason === "duplicate" ? " as duplicate" : "";
  const card = (c: IssueComment) => (
    <IssueCommentCard key={c.id} role={roleOf(c)} anchor={`comment-${c.id}`} author={c.author.slug} createdAt={c.created_at} editedAt={c.edited_at} bodyHtml={c.body_html} body={c.body} reactions={c.reactions ?? []}
      canEdit={!!user && mine(c.author.slug)} signedIn={!!user} owner={owner} repo={repo} onReact={(e) => react(e, c.id)} onQuote={user ? quote : undefined} onReference={user ? reference : undefined}
      onSave={(b) => run(() => api("PATCH", `${base}/comments/${c.id}`, { body: b }), "Saved")} onDelete={() => run(() => api("DELETE", `${base}/comments/${c.id}`), "Comment deleted")} />
  );

  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      <NewActivityPill show={live.pending} onClick={live.apply} />
      {editTitle === null ? (
        <div className="flex flex-wrap items-start gap-2">
          <h1 className="h1 m-0 min-w-0 flex-1">{i.title} <span className="num">#{i.number}</span></h1>
          {user && <Button size="sm" variant="outline" onClick={() => setEditTitle(i.title)}>Edit</Button>}
          {user && <Button size="sm" onClick={() => nav(`/${owner}/${repo}/issues/new`)}>New Issue</Button>}
        </div>
      ) : (
        <div className="flex gap-2"><Input aria-label="Issue title" value={editTitle} onChange={(e) => setEditTitle(e.target.value)} autoFocus />
          <Button onClick={() => patch({ title: editTitle }).then(() => setEditTitle(null))}>Save</Button><Button variant="outline" onClick={() => setEditTitle(null)}>Cancel</Button></div>
      )}
      <div className="my-2.5 flex flex-wrap items-center gap-2 border-b border-border pb-3">
        <StateBadge state={i.state === "open" ? "Open" : "Closed"} />
        {i.state === "closed" && reason && <span className="text-xs text-muted-foreground">Closed{reason}</span>}
        {i.pinned && <Badge variant="info">Pinned</Badge>}
        <span className="text-xs text-muted-foreground"><b>{i.author.slug}</b> opened this {ago(i.created_at)} · {i.comment_count} comments</span>
      </div>
      {i.locked && <div className="mb-3"><Alert variant="warning" title="This conversation is locked">{i.lock_reason ? `Locked as ${i.lock_reason}. ` : ""}Only people with write access can comment.</Alert></div>}
      <div className="grid2">
        <div>
          <PlanPanel owner={owner} repo={repo} number={i.number} />
<div className="tl">
          <IssueCommentCard role={roleOf(i)} anchor="issue-body" author={i.author.slug} createdAt={i.created_at} bodyHtml={i.body_html} body={i.body} reactions={i.reactions ?? []} canEdit={!!user && mine(i.author.slug)} signedIn={!!user}
            owner={owner} repo={repo} onReact={(e) => react(e)} onQuote={user ? quote : undefined} onReference={user ? reference : undefined} onSave={(b) => patch({ body: b }, "Saved")} />
          {i.comments.map((c) => (c.kind === "event" ? <TimelineEvent key={c.id} c={c} /> : card(c)))}</div>
          {user ? (
            <div className="cmt"><div className="cmt-av"><Avatar who={user.username} size={32} /></div><div className="comment"><div className="hd"><b style={{ fontWeight: 600 }}>Write a comment</b></div><div className="bd">
              <MarkdownEditor label="Comment" value={reply} onChange={setReply} owner={owner} repo={repo} rows={4} placeholder="Markdown supported. ⌘Enter to comment." onSubmit={send} inputRef={composer} />
              <div className="mt-2 flex justify-end gap-2">
                {i.state === "open"
                  ? <Button variant="outline" onClick={() => patch({ state: "closed", state_reason: "completed" }, "Issue closed")}>Close Issue</Button>
                  : <Button variant="outline" onClick={() => patch({ state: "open" }, "Issue reopened")}>Reopen Issue</Button>}
                <Button disabled={!reply.trim()} onClick={send}>Comment</Button>
              </div>
            </div></div></div>
          ) : <p className="hint">Sign in to comment.</p>}
        </div>
        <IssueSidebar issue={i} owner={owner} repo={repo} signedIn={!!user} onPatch={(p) => patch(p)}>
          {i.kind === "issue" && <LeaseClaimPanel owner={owner} repo={repo} number={i.number} />}
          <IssueNotifications base={base} signedIn={!!user} rev={rev} />
          {user && <ConversationAdmin issue={i} base={base} onChanged={refresh} onDeleted={() => nav(`/${owner}/${repo}/issues`)} onTransferred={(to, num) => nav(`/${to}/issues/${num}`)} />}
        </IssueSidebar>
      </div>
    </div>
  );
}
