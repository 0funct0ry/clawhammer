import { Box } from "../components/Box";
import { Tabs } from "../components/Tabs";
import { useUser } from "../lib/session";
import { ChangePasswordForm } from "./ChangePasswordForm";
import { ProfileForm } from "./ProfileForm";

/** User settings (`/settings`, `/settings/password`): profile and password for the signed-in user. */
export function UserSettings({ section = "profile" }: { section?: string }) {
  const user = useUser();
  const sec = section === "password" ? "password" : "profile";
  if (!user) return null;
  return (
    <div className="page">
      <h1 className="h1">Settings</h1>
      <p className="sub">Signed in as @{user.username}</p>
      <Tabs items={[{ id: "profile", label: "Profile", to: "/settings" }, { id: "password", label: "Password", to: "/settings/password" }]} active={sec} />
      <Box title={sec === "profile" ? "Profile" : "Change password"}><div style={{ padding: 14 }}>{sec === "profile" ? <ProfileForm key={user.id} user={user} /> : <ChangePasswordForm />}</div></Box>
    </div>
  );
}
