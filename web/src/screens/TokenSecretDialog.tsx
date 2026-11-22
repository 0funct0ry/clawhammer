import { Button } from "../components/Button";
import { CopyField } from "../components/CopyField";
import { Dialog } from "../components/Dialog";

/** Reveal-once dialog for a freshly created token: the secret is shown here and never again. `secret` null keeps it closed. */
export function TokenSecretDialog({ secret, onClose }: { secret: string | null; onClose: () => void }) {
  return (
    <Dialog open={secret !== null} title="Copy your new token" onClose={onClose} footer={<Button variant="pri" onClick={onClose}>Done</Button>}>
      <p style={{ marginTop: 0 }}>This is the only time the token is shown. Store it somewhere safe; use it as the password for Git over HTTP or as a Bearer token for the API.</p>
      <CopyField label="Token" value={secret ?? ""} />
    </Dialog>
  );
}
