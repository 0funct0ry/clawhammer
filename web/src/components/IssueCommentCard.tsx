import { useState } from "react";
import { Avatar } from "./Avatar";
import { Button } from "./Button";
import { Markdown } from "./Markdown";
import { MarkdownEditor } from "./MarkdownEditor";
import { ReactionBar } from "./ReactionBar";
import { ago } from "../lib/browse";
import type { Reaction } from "../lib/issues";
import { Comment } from "../parts/Comment";

/**
 * A comment (or the Issue body, which has no id) as a card: author, age, "edited", rendered Markdown and a
 * reaction bar. `canEdit` adds Edit/Delete; editing swaps the body for a MarkdownEditor with Save/Cancel.
 * `onReact`, `onSave` and `onDelete` call the API; the parent re-fetches afterwards.
 */
export function IssueCommentCard({ author, createdAt, editedAt, bodyHtml, body, reactions, canEdit, signedIn, owner, repo, onReact, onSave, onDelete }: {
  author: string; createdAt: string; editedAt?: string | null; bodyHtml?: string; body: string; reactions: Reaction[]; canEdit: boolean; signedIn: boolean;
  owner: string; repo: string; onReact: (emoji: string) => void; onSave: (body: string) => Promise<void>; onDelete?: () => void;
}) {
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(body);
  return (
    <Comment head={<><Avatar who={author} sm /><b style={{ fontWeight: 600 }}>{author}</b><span className="hint">commented {ago(createdAt)}{editedAt ? " · edited" : ""}</span>
      {canEdit && !editing && <span className="end"><Button sm onClick={() => { setDraft(body); setEditing(true); }}>Edit</Button>{onDelete && <Button sm onClick={onDelete}>Delete</Button>}</span>}</>}>
      {editing ? (
        <>
          <MarkdownEditor label="Edit comment" value={draft} onChange={setDraft} owner={owner} repo={repo} onSubmit={() => onSave(draft).then(() => setEditing(false))} />
          <div className="row" style={{ marginTop: 8, justifyContent: "flex-end" }}><Button onClick={() => setEditing(false)}>Cancel</Button><Button variant="pri" onClick={() => onSave(draft).then(() => setEditing(false))}>Save</Button></div>
        </>
      ) : (
        <>
          {bodyHtml ? <Markdown html={bodyHtml} /> : <p className="hint">No description provided.</p>}
          <div style={{ marginTop: 8 }}><ReactionBar reactions={reactions} onToggle={onReact} disabled={!signedIn} /></div>
        </>
      )}
    </Comment>
  );
}
