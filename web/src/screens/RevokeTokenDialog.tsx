import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import type { Token } from "../lib/repos";

/** Confirmation before revoking a token; `token` null keeps it closed. Revoking cannot be undone. */
export function RevokeTokenDialog({ token, onClose, onConfirm }: { token: Token | null; onClose: () => void; onConfirm: (t: Token) => void }) {
  return (
    <Dialog open={token !== null} title="Revoke token" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" onClick={() => token && onConfirm(token)}>Revoke token</Button>
    </>}>
      <p style={{ marginTop: 0 }}>Anything using <b>{token?.name}</b> (<code>{token?.prefix}…</code>) will stop working immediately. This cannot be undone.</p>
    </Dialog>
  );
}
