import { Button } from "../components/Button";
import { Dialog } from "../components/ui/Dialog";
import type { RunnerJson } from "../lib/runners";

/** Confirmation before removing a Runner; `runner` null keeps it closed. Its token stops working at once and any Job it runs is requeued. */
export function RemoveRunnerDialog({ runner, onClose, onConfirm }: { runner: RunnerJson | null; onClose: () => void; onConfirm: (r: RunnerJson) => void }) {
  return (
    <Dialog open={runner !== null} title="Remove Runner" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => runner && onConfirm(runner)}>Remove Runner</Button>
    </>}>
      <p style={{ marginTop: 0 }}><b>{runner?.name}</b> will stop working immediately and any Job it is running goes back to the queue. To use the machine again, register it with a new token.</p>
    </Dialog>
  );
}
