import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";

/** What a confirmed Mirror action does; the dialog shows the matching explanation and button. */
export type MirrorAction = "remove" | "convert" | "retrust";
const TEXT: Record<MirrorAction, [string, string, string]> = {
  remove: ["Remove Mirror", "Remove this Mirror and its stored credential? A pull Mirror's Repository becomes writable. This cannot be undone.", "Remove Mirror"],
  convert: ["Convert to a regular Repository", "Stop following the source and make this Repository writable. All data is kept. This cannot be undone.", "Convert"],
  retrust: ["Trust the new SSH host key", "The server's host key changed. Only continue if you know why: the next connection will pin whatever key the server presents.", "Trust new key"],
};

/** Confirmation sheet for removing, converting or re-trusting a Mirror (`action` null = closed). */
export function MirrorConfirmDialog({ action, url, onClose, onConfirm }: { action: MirrorAction | null; url: string; onClose: () => void; onConfirm: (a: MirrorAction) => void }) {
  const [title, body, button] = TEXT[action ?? "remove"];
  return (
    <Dialog open={!!action} title={title} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => action && onConfirm(action)}>{button}</Button>
    </>}>
      <p><code>{url}</code></p>
      <p>{body}</p>
    </Dialog>
  );
}
