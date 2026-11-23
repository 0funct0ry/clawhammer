import { Box } from "../components/Box";
import { Tabs } from "../components/Tabs";
import { useUser } from "../lib/session";
import { ChangePasswordForm } from "./ChangePasswordForm";
import { ProfileForm } from "./ProfileForm";
import { GpgKeysPanel } from "./GpgKeysPanel";
import { SshKeysPanel } from "./SshKeysPanel";
import { TokensPanel } from "./TokensPanel";

/** User settings (`/settings`, `/settings/password`, `/settings/tokens`, `/settings/keys`): profile, password, Personal Access Tokens and SSH keys for the signed-in user. */
export function UserSettings({ section = "profile" }: { section?: string }) {
  const user = useUser();
  const sec = section === "password" || section === "tokens" || section === "keys" || section === "gpg" ? section : "profile";
  if (!user) return null;
  return (
    <div className="page">
      <h1 className="h1">Settings</h1>
      <p className="sub">Signed in as @{user.username}</p>
      <Tabs items={[{ id: "profile", label: "Profile", to: "/settings" }, { id: "tokens", label: "Tokens", to: "/settings/tokens" }, { id: "keys", label: "SSH keys", to: "/settings/keys" }, { id: "gpg", label: "GPG keys", to: "/settings/gpg" }, { id: "password", label: "Password", to: "/settings/password" }]} active={sec} />
      {sec === "tokens" ? <Box title="Personal Access Tokens"><TokensPanel /></Box>
        : sec === "gpg" ? <Box title="GPG keys"><GpgKeysPanel /></Box>
        : sec === "keys" ? <Box title="SSH keys"><SshKeysPanel /></Box>
        : <Box title={sec === "profile" ? "Profile" : "Change password"}><div style={{ padding: 14 }}>{sec === "profile" ? <ProfileForm key={user.id} user={user} /> : <ChangePasswordForm />}</div></Box>}
    </div>
  );
}
