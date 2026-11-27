import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { DangerZone } from "../components/ui/DangerZone";
import { FormRow } from "../components/ui/FormRow";
import { Input } from "../components/ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setUser, signOut, type User } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { EmailsPanel } from "./EmailsPanel";

/**
 * Settings › Account: change username (the old one redirects for 90 days), email addresses, and delete account.
 * Deleting needs your password and the typed username; it is refused while you still own Repositories.
 */
export function SettingsAccount({ user }: { user: User }) {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [pw, setPw] = useState("");
  const [err, setErr] = useState("");
  const run = async (fn: () => Promise<void>) => { setErr(""); try { await fn(); } catch (e) { setErr(errorText(e)); } };
  return (
    <>
      <FormError message={err} />
      <Box title="Username">
        <div className="px-3">
          <FormRow label="Change username" help="Your old username redirects for 90 days." htmlFor="ac-un">
            <div className="row"><Input id="ac-un" value={name} placeholder={user.username} onChange={(e) => setName(e.target.value.toLowerCase())} />
              <Button disabled={!name || name === user.username} onClick={() => run(async () => { const r = await api<{ user: User }>("POST", "/user/rename", { username: name }); setUser({ ...user, ...r.user }); toast("Username changed"); navigate("/settings/account"); })}>Change</Button></div>
          </FormRow>
        </div>
      </Box>
      <Box title="Email addresses"><EmailsPanel /></Box>
      <Box title="Delete account"><div className="px-3">
        <FormRow label="Your password" help="Required to delete your account." htmlFor="ac-pw"><Input id="ac-pw" type="password" autoComplete="current-password" value={pw} onChange={(e) => setPw(e.target.value)} /></FormRow>
      </div></Box>
      <DangerZone actions={[{ id: "delete", title: "Delete your account", help: "Transfer or delete your Repositories first. This cannot be undone.", button: "Delete account", confirmName: user.username, disabled: !pw,
        onConfirm: () => void run(async () => { await api("DELETE", "/user", { password: pw }); await signOut().catch(() => undefined); navigate("/"); }) }]} />
    </>
  );
}
