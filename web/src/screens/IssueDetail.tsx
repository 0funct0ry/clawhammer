import { useRef, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { IssueCommentCard } from "../components/IssueCommentCard";
import { IssueSidebar } from "../components/IssueSidebar";
import { Input } from "../components/Input";
import { MarkdownEditor } from "../components/MarkdownEditor";
import { StatusIcon } from "../components/StatusIcon";
import { TimelineEvent } from "../components/TimelineEvent";
import { toast } from "../components/toastBus";
import { Avatar } from "../components/Avatar";
import { api } from "../lib/api";
import { ago } from "../lib/browse";
import { errorText } from "../lib/errorText";
import { issuesApi, type IssueDoc } from "../lib/issues";
import { useKey } from "../lib/useKey";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { IssueDetailMock } from "./IssueDetailMock";
import { NotFound } from "./NotFound";
import { RepoGate } from "./RepoGate";

/** Issue page: title and state, body, timeline (comments plus label/assignee/close events), reactions, composer with Close/Reopen, and the sidebar. Keys: `e` edit title, `r` reply, ⌘Enter submit. */
export function IssueDetail({ owner, repo, n }: { owner: string; repo: string; n: number }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<IssueDetailMock owner={owner} repo={repo} n={n} />}>
      {(d) => <DetailBody owner={owner} repo={repo} n={n} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function DetailBody({ owner, repo, n, visibility }: { owner: string; repo: string; n: number; visibility: string }) {
  const user = useUser();
  const [rev, setRev] = useState(0);
  const base = `${issuesApi(owner, repo)}/issues/${n}`;
  const s = useApiGet<IssueDoc>(`${base}?r=${rev}`);
  const [reply, setReply] = useState("");
  const [editTitle, setEditTitle] = useState<string | null>(null);
  const composer = useRef<HTMLTextAreaElement | null>(null);
  const refresh = () => setRev((r) => r + 1);
  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    try { await fn(); if (ok) toast(ok); refresh(); } catch (e) { toast(errorText(e), "error"); }
  };
  useKey("e", () => s.data && user && setEditTitle(s.data.title), !!user);
  useKey("r", () => composer.current?.focus(), !!user);

  if (s.loading && !s.data) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (s.error?.status === 404) return <NotFound />;
  if (s.error || !s.data) return <div className="page"><p className="sub" role="alert">{s.error?.message ?? "Could not load this Issue."}</p></div>;
  const i = s.data;
  const patch = (p: Record<string, unknown>, ok?: string) => run(() => api("PATCH", base, p), ok);
  const react = (emoji: string, commentId?: string) => run(() => api("POST", `${base}/reactions`, { emoji, comment_id: commentId ?? "" }));
  const send = () => reply.trim() && run(async () => { await api("POST", `${base}/comments`, { body: reply }); setReply(""); }, "Comment added");
  const mine = (slug: string) => user?.username === slug;

  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      {editTitle === null ? (
        <h1 className="h1">{i.title} <span className="num">#{i.number}</span></h1>
      ) : (
        <div className="row"><Input aria-label="Issue title" value={editTitle} onChange={(e) => setEditTitle(e.target.value)} autoFocus />
          <Button variant="pri" onClick={() => patch({ title: editTitle }).then(() => setEditTitle(null))}>Save</Button><Button onClick={() => setEditTitle(null)}>Cancel</Button></div>
      )}
      <div className="row" style={{ margin: "8px 0 14px" }}>
        <Chip tone={i.state === "open" ? "ok" : "ghost"}><StatusIcon s={i.state === "open" ? "open" : "skip"} /> {i.state === "open" ? "Open" : `Closed${i.state_reason === "not_planned" ? " as not planned" : i.state_reason === "duplicate" ? " as duplicate" : ""}`}</Chip>
        <span className="hint">{i.author.slug} opened this {ago(i.created_at)}, {i.comment_count} comments</span>
      </div>
      <div className="grid2">
        <div>
          <IssueCommentCard author={i.author.slug} createdAt={i.created_at} bodyHtml={i.body_html} body={i.body} reactions={i.reactions ?? []} canEdit={!!user && mine(i.author.slug)} signedIn={!!user}
            owner={owner} repo={repo} onReact={(e) => react(e)} onSave={(b) => patch({ body: b }, "Saved")} />
          <div className="tl">
            {i.comments.map((c) => c.kind === "event" ? <TimelineEvent key={c.id} c={c} /> : (
              <IssueCommentCard key={c.id} author={c.author.slug} createdAt={c.created_at} editedAt={c.edited_at} bodyHtml={c.body_html} body={c.body} reactions={c.reactions ?? []}
                canEdit={!!user && mine(c.author.slug)} signedIn={!!user} owner={owner} repo={repo} onReact={(e) => react(e, c.id)}
                onSave={(b) => run(() => api("PATCH", `${base}/comments/${c.id}`, { body: b }), "Saved")} onDelete={() => run(() => api("DELETE", `${base}/comments/${c.id}`), "Comment deleted")} />
            ))}
          </div>
          {user ? (
            <div className="comment"><div className="hd"><Avatar who={user.username} sm /><b>Write a comment</b></div><div className="bd">
              <MarkdownEditor label="Comment" value={reply} onChange={setReply} owner={owner} repo={repo} rows={4} placeholder="Markdown supported. ⌘Enter to comment." onSubmit={send} inputRef={composer} />
              <div className="row" style={{ marginTop: 8, justifyContent: "flex-end" }}>
                {i.state === "open"
                  ? <Button onClick={() => patch({ state: "closed", state_reason: "completed" }, "Closed as completed")}>Close as completed</Button>
                  : <Button onClick={() => patch({ state: "open" }, "Reopened")}>Reopen</Button>}
                <Button variant="pri" disabled={!reply.trim()} onClick={send}>Comment</Button>
              </div>
            </div></div>
          ) : <p className="hint">Sign in to comment.</p>}
        </div>
        <IssueSidebar issue={i} owner={owner} repo={repo} signedIn={!!user} onPatch={(p) => patch(p)} />
      </div>
    </div>
  );
}
