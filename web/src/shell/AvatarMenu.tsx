import { Avatar } from "../components/ui/Avatar";
import { DropdownMenu, type MenuEntry } from "../components/ui/DropdownMenu";
import { Icon, type IconName } from "../icons/Icon";
import { signOut, useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";

const ic = (name: IconName) => <Icon name={name} size={16} />;

/**
 * Avatar menu (mockup `user` popover): account card (avatar, name, @handle and "site admin"), Your profile, Starred, Settings (G S),
 * Site administration (admins only), Toggle theme, Keyboard shortcuts (?) and Sign out, each with a leading icon.
 * Subscriptions is omitted until a Subscriptions page exists.
 */
export function AvatarMenu({ onTheme }: { onTheme: () => void }) {
  const navigate = useNavigate();
  const user = useUser();
  if (!user) return null;
  const items: MenuEntry[] = [
    {
      type: "header",
      content: (
        <div className="flex items-center gap-2.5">
          <Avatar name={user.display_name} size="lg" className="!size-9 !text-[13px]" />
          <div className="min-w-0">
            <div className="truncate text-sm font-semibold text-foreground">{user.display_name}</div>
            <div className="truncate text-xs text-muted-foreground">@{user.username}{user.is_site_admin ? " · site admin" : ""}</div>
          </div>
        </div>
      ),
    },
    { type: "separator" },
    { label: "Your profile", icon: ic("user"), onSelect: () => navigate(`/${user.username}`) },
    { label: "Starred", icon: ic("star"), onSelect: () => navigate("/-/starred") },
    { label: "Transfer requests", icon: ic("merge"), onSelect: () => navigate("/-/transfers") },
    { label: "Settings", icon: ic("settings"), shortcut: "G S", onSelect: () => navigate("/settings") },
    ...(user.is_site_admin ? [{ type: "separator" as const }, { label: "Site administration", icon: ic("shield"), onSelect: () => navigate("/admin") }] : []),
    { type: "separator" },
    { label: "Toggle theme", icon: ic("moon"), onSelect: onTheme },
    { label: "Keyboard shortcuts", icon: ic("keyboard"), shortcut: "?", onSelect: () => window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" })) },
    { type: "separator" },
    { label: "Sign out", icon: ic("logout"), destructive: true, onSelect: () => { void signOut().then(() => navigate("/sign-in")); } },
  ];
  return <DropdownMenu label="Account menu" align="end" triggerClassName="ib" trigger={<Avatar name={user.display_name} />} items={items} />;
}
