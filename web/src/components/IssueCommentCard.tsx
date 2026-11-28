import { useState } from "react";
import { Avatar } from "./Avatar";
import { Badge } from "./ui/Badge";
import { DropdownMenu } from "./ui/DropdownMenu";
import { Markdown } from "./Markdown";
import { MarkdownEditor } from "./MarkdownEditor";
import { Button } from "./Button";
import { ReactionBar } from "./ReactionBar";
import { ago } from "../lib/browse";
import type { Reaction } from "../lib/issues";
import { Comment } from "../parts/Comment";

/**
 * A comment (or the Issue body, which has no id) as a card: author with an optional role badge (`role`: Author, Owner, Member or Agent),
 * age, "edited", rendered Markdown and a reaction bar. A kebab menu offers Edit and Delete (when `canEdit`), Copy link (`anchor`),
 * Quote reply (`onQuote`) and Reference in new issue (`onReference`); editing swaps the body for a MarkdownEditor with Save/Cancel.
 * `onReact`, `onSave` and `onDelete` call the API; the parent re-fetches afterwards.
 */
export function IssueCommentCard({ role, anchor, onQuote, onReference, author, createdAt, editedAt, bodyHtml, body, reactions, canEdit, signedIn, owner, repo, onReact, onSave, onDelete }: {
  role?: string; anchor?: string; onQuote?: (body: string) => void; onReference?: () => void;
  author: string; createdAt: string; editedAt?: string | null; bodyHtml?: string; body: string; reactions: Reaction[]; canEdit: boolean; signedIn: boolean;
  owner: string; repo: string; onReact: (emoji: string) => void; onSave: (body: string) => Promise<void>; onDelete?: () => void;
}) {
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(body);
  return (
    <Comment id={anchor} avatar={<Avatar who={author} size={32} />} head={<><b style={{ fontWeight: 600 }}>{author}</b><span className="hint">commented {ago(createdAt)}{editedAt ? " · edited" : ""}</span>
{role && <Badge variant={role === "Agent" ? "agent" : "outline"}>{role}</Badge>}
      {!editing && <span className="end" style={{ marginLeft: "auto" }}><DropdownMenu label="More actions" trigger="⋯" align="end" triggerClassName="rounded-md px-1.5 text-muted-foreground hover:bg-accent"
        items={[
          ...(canEdit ? [{ label: "Edit", onSelect: () => { setDraft(body); setEditing(true); } }] : []),
          ...(anchor ? [{ label: "Copy link", onSelect: () => { void navigator.clipboard?.writeText(`${window.location.origin}${window.location.pathname}#${anchor}`); } }] : []),
          ...(onQuote ? [{ label: "Quote reply", onSelect: () => onQuote(body) }] : []),
          ...(onReference ? [{ label: "Reference in new issue", onSelect: onReference }] : []),
          ...(canEdit && onDelete ? [{ type: "separator" as const }, { label: "Delete", destructive: true, onSelect: onDelete }] : []),
        ]} /></span>}
      </>}>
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
