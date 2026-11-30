import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";

/** Confirmation before deleting a Secret or Variable; `name` null keeps it closed. Pipelines that reference it will see an empty value. */
export function DeleteCiEntryDialog({ name, noun, onClose, onConfirm }: { name: string | null; noun: "secret" | "variable"; onClose: () => void; onConfirm: (name: string) => void }) {
  return (
    <Dialog open={name !== null} title={`Delete ${noun}`} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => name && onConfirm(name)}>Delete {noun}</Button>
    </>}>
      <p style={{ marginTop: 0 }}>Pipelines that use <b>{name}</b> will receive an empty value from now on.</p>
    </Dialog>
  );
}
