import { useState } from "react";
import { ago } from "../lib/browse";
import { applicable, suggestionOf, type Thread } from "../lib/reviews";
import { Avatar } from "./Avatar";
import { Button } from "./Button";
import { Chip } from "./Chip";
import { MarkdownEditor } from "./MarkdownEditor";

/**
 * One inline review thread under a diff line: the root comment and replies (Markdown), a Pending
 * badge for unsubmitted comments, an Outdated badge when the lines changed, and a Resolved state.
 * A ```suggestion fence renders as a −/+ block with "Apply suggestion" and "Add to batch" (only when
 * `applicable`, i.e. current and unresolved). Reply, Resolve/Unresolve and Delete call back to the page.
 */
export function ReviewThread({ thread, owner, repo, signedIn, canApply, batch, original, onReply, onResolve, onApply, onToggleBatch, onDelete }: {
  thread: Thread; owner: string; repo: string; signedIn: boolean; canApply: boolean; batch: boolean;
  original?: string[]; onReply: (body: string) => Promise<void> | void; onResolve: (resolved: boolean) => void;
  onApply: () => void; onToggleBatch: () => void; onDelete: (id: string) => void;
}) {
  const [replying, setReplying] = useState(false);
  const [text, setText] = useState("");
  const { root, replies } = thread;
  const sug = suggestionOf(root.body);
  const reply = async () => {
    if (!text.trim()) return;
    await onReply(text);
    setText(""); setReplying(false);
  };
  return (
    <div className="thread" role="group" aria-label={`Thread on ${root.path}:${root.line}`}>
      {[root, ...replies].map((c, i) => (
        <div className="cm" key={c.id}>
          <div className="row" style={{ gap: 6 }}>
            <Avatar who={c.author.slug} sm /><b>{c.author.slug}</b><span className="hint">{ago(c.created_at)}</span>
            {c.pending && <Chip tone="straw">Pending</Chip>}
            {i === 0 && root.outdated && <Chip>Outdated</Chip>}
            {i === 0 && root.resolved && <Chip tone="ok">{root.applied ? "Applied" : "Resolved"}</Chip>}
            <span style={{ flex: 1 }} />
            {signedIn && <button type="button" className="linklike" aria-label="Delete comment" onClick={() => onDelete(c.id)}>Delete</button>}
          </div>
          {c.body_html ? <div className="md" dangerouslySetInnerHTML={{ __html: c.body_html }} /> : <p>{c.body}</p>}
          {i === 0 && sug && (
            <div className="sugg" aria-label="Suggested change">
              {(original ?? []).map((l, k) => <div key={`o${k}`} className="d">− {l}</div>)}
              {sug.map((l, k) => <div key={`n${k}`} className="a">+ {l}</div>)}
              {applicable(thread) && canApply && (
                <div className="row" style={{ padding: 6 }}>
                  <Button sm variant="pri" onClick={onApply}>Apply suggestion</Button>
                  <Button sm variant={batch ? "pri" : "default"} aria-pressed={batch} onClick={onToggleBatch}>{batch ? "Remove from batch" : "Add suggestion to batch"}</Button>
                </div>
              )}
            </div>
          )}
        </div>
      ))}
      {signedIn && !root.pending && (
        <div className="cm">
          {replying ? (
            <>
              <MarkdownEditor label="Reply" value={text} onChange={setText} owner={owner} repo={repo} rows={3} placeholder="Reply…" onSubmit={() => void reply()} />
              <div className="row" style={{ marginTop: 6, justifyContent: "flex-end" }}>
                <Button sm onClick={() => setReplying(false)}>Cancel</Button>
                <Button sm variant="pri" disabled={!text.trim()} onClick={() => void reply()}>Reply</Button>
              </div>
            </>
          ) : (
            <div className="row">
              <Button sm onClick={() => setReplying(true)}>Reply…</Button>
              <Button sm onClick={() => onResolve(!root.resolved)}>{root.resolved ? "Unresolve conversation" : "Resolve conversation"}</Button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
