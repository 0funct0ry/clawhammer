import { useState } from "react";
import { Button } from "./Button";
import { MarkdownEditor } from "./MarkdownEditor";

/**
 * Composer shown under a diff line when a line number is clicked (or a range is selected with Shift).
 * "Add suggestion" inserts a ```suggestion fence pre-filled with the selected line(s) so the reviewer only edits them.
 * "Add review comment" buffers the comment in the pending review; "Add single comment" posts it at once.
 * ⌘Enter submits as a review comment, Esc-by-button cancels. `initial` is the text of the selected line(s).
 */
export function InlineComposer({ owner, repo, label, initial, onSubmit, onCancel }: {
  owner: string; repo: string; label: string; initial: string;
  onSubmit: (body: string, single: boolean) => Promise<void> | void; onCancel: () => void;
}) {
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);
  const send = async (single: boolean) => {
    if (!body.trim() || busy) return;
    setBusy(true);
    try { await onSubmit(body, single); } finally { setBusy(false); }
  };
  return (
    <div className="thread" role="group" aria-label={`Composer for ${label}`}>
      <div className="cm">
        <MarkdownEditor label={`Comment on ${label}`} value={body} onChange={setBody} owner={owner} repo={repo} rows={4} placeholder="Leave a comment. ⌘Enter adds it to your review." onSubmit={() => void send(false)} />
        <div className="row" style={{ marginTop: 8 }}>
          <Button sm onClick={() => setBody((b) => `${b}${b && !b.endsWith("\n") ? "\n" : ""}\`\`\`suggestion\n${initial}\n\`\`\`\n`)}>± Add suggestion</Button>
          <span style={{ flex: 1 }} />
          <Button sm onClick={onCancel}>Cancel</Button>
          <Button sm disabled={!body.trim() || busy} onClick={() => void send(true)}>Add single comment</Button>
          <Button sm variant="pri" disabled={!body.trim() || busy} onClick={() => void send(false)}>Add review comment</Button>
        </div>
      </div>
    </div>
  );
}
