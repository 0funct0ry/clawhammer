import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";

/** Confirmation before approving a fork pull request Run. Warns that approval lets the Run read the Repository's Secrets, so the changes must be reviewed first. */
export function ApproveRunDialog({ open, onClose, onConfirm }: { open: boolean; onClose: () => void; onConfirm: () => void }) {
  return (
    <Dialog open={open} title="Approve this Run?" onClose={onClose} footer={<>
      <Button variant="outline" onClick={onClose}>Cancel</Button>
      <Button onClick={onConfirm}>Approve and run</Button>
    </>}>
      <p className="m-0">Approving lets this Run read the Repository&apos;s Secrets. Review the changes first.</p>
    </Dialog>
  );
}
