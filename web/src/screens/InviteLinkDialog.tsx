import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";

/** Shows a freshly created invite link once (the token is never retrievable again) with a Copy button. */
export function InviteLinkDialog({ link, onClose }: { link: string | null; onClose: () => void }) {
  const copy = async () => {
    try { await navigator.clipboard.writeText(link ?? ""); toast("Invite link copied"); } catch { toast("Select the link and copy it"); }
  };
  return (
    <Dialog open={link !== null} title="Invite link" onClose={onClose} footer={<><Button onClick={copy}>Copy link</Button><Button variant="pri" onClick={onClose}>Done</Button></>}>
      <p className="sub" style={{ marginTop: 0 }}>Send this link to the person you want to invite. It works once and expires in 7 days. You will not see it again.</p>
      <Input aria-label="Invite URL" readOnly value={link ?? ""} onFocus={(e) => e.currentTarget.select()} />
    </Dialog>
  );
}
