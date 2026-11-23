import { Avatar } from "../components/ui/Avatar";
import { DropdownMenu, type MenuEntry } from "../components/ui/DropdownMenu";
import { signOut, useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";

/** Avatar menu: profile, Settings, Site administration (admins only), theme, shortcuts and sign out. Starred is omitted (no stars until accepted). */
export function AvatarMenu({ onTheme }: { onTheme: () => void }) {
  const navigate = useNavigate();
  const user = useUser();
  if (!user) return null;
  const items: MenuEntry[] = [
    { type: "label", label: `${user.display_name} · @${user.username}${user.is_site_admin ? " · site admin" : ""}` },
    { label: "Your profile", onSelect: () => navigate(`/${user.username}`) },
    { label: "Settings", onSelect: () => navigate("/settings") },
    ...(user.is_site_admin ? [{ label: "Site administration", onSelect: () => navigate("/admin") }] : []),
    { type: "separator" },
    { label: "Toggle theme", onSelect: onTheme },
    { label: "Keyboard shortcuts", shortcut: "?", onSelect: () => window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" })) },
    { type: "separator" },
    { label: "Sign out", destructive: true, onSelect: () => { void signOut().then(() => navigate("/sign-in")); } },
  ];
  return <DropdownMenu label="Account menu" align="end" triggerClassName="ib" trigger={<Avatar name={user.display_name} />} items={items} />;
}
