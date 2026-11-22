import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import type { SshKey } from "../lib/repos";

/** Confirmation before removing an SSH key or deploy key; `sshKey` null keeps it closed. Anything using the key loses access immediately. */
export function RemoveSshKeyDialog({ sshKey, onClose, onConfirm }: { sshKey: SshKey | null; onClose: () => void; onConfirm: (k: SshKey) => void }) {
  return (
    <Dialog open={sshKey !== null} title="Remove SSH key" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => sshKey && onConfirm(sshKey)}>Remove key</Button>
    </>}>
      <p style={{ marginTop: 0 }}>Anything using <b>{sshKey?.title}</b> (<code>{sshKey?.fingerprint}</code>) will stop working immediately.</p>
    </Dialog>
  );
}
