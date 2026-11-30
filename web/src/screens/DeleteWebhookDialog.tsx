import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import type { Webhook } from "../lib/webhooks";

/** Confirmation sheet before deleting a Webhook and its delivery log (`hook` null = closed). */
export function DeleteWebhookDialog({ hook, onClose, onConfirm }: { hook: Webhook | null; onClose: () => void; onConfirm: (h: Webhook) => void }) {
  return (
    <Dialog open={!!hook} title="Delete Webhook" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => hook && onConfirm(hook)}>Delete Webhook</Button>
    </>}>
      <p>Delete <strong>{hook?.name || hook?.url}</strong>? Its delivery log is deleted too. This cannot be undone.</p>
    </Dialog>
  );
}
