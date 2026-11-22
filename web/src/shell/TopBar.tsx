import { Avatar } from "../components/Avatar";
import { IconButton } from "../components/IconButton";
import { Kbd } from "../components/Kbd";
import { Menu } from "../components/Menu";
import { Brand } from "../icons/Brand";
import { Icon } from "../icons/Icon";
import { toggleAgents } from "../lib/agentFeatures";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { signOut, useUser } from "../lib/session";
import { useMyOrgs } from "../lib/myOrgs";

/**
 * Mockup top bar: brand, account/Organization switcher (`.ws`), search that opens
 * the palette, then Create (dropdown: New Organization, New Repository), Notifications, theme toggle, the demo agent-features
 * toggle and the signed-in avatar.
 */
export function TopBar({ onPalette, onNewRepo, onNewOrg, onTheme }: { onPalette: () => void; onNewRepo: () => void; onNewOrg: () => void; onTheme: () => void }) {
  const navigate = useNavigate();
  const user = useUser();
  const orgs = useMyOrgs();
  if (!user) return null;
  const me = user.username;
  return (
    <header className="top">
      <Link to="/" className="brand" style={{ color: "var(--text)", textDecoration: "none" }}><Brand />clawhammer</Link>
      <Menu label="Switch account or Organization" triggerClass="ws" trigger={<><span className="sq">{me[0]?.toUpperCase()}</span>{me}<Icon name="chevron" size={12} /></>} items={[
        { id: "me", group: "Personal account", icon: <Icon name="user" />, label: user.display_name, onSelect: () => navigate(`/${me}`) },
        ...orgs.map((o) => ({ id: `org-${o.slug}`, group: "Organizations", icon: <Icon name="org" />, label: o.display_name || o.slug, onSelect: () => navigate(`/${o.slug}`) })),
        { id: "new", divider: true, icon: <Icon name="plus" />, label: "New Organization", onSelect: onNewOrg },
      ]} />
      <div className="search" role="button" tabIndex={0} aria-label="Search or jump to" onClick={onPalette} onKeyDown={(e) => e.key === "Enter" && onPalette()}>
        <svg width="14" height="14" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7" fill="none" stroke="currentColor" strokeWidth="2" /><path d="m20 20-3.5-3.5" stroke="currentColor" strokeWidth="2" /></svg>
        <span>Search or jump to…</span><Kbd>⌘K</Kbd>
      </div>
      <div className="sp" />
      <Menu label="Create" triggerClass="ib" trigger={<Icon name="plus" size={16} strokeWidth={2} />} items={[
        { id: "org", icon: <Icon name="org" />, label: "New Organization", onSelect: onNewOrg },
        { id: "repo", icon: <Icon name="repo" />, label: "New Repository", onSelect: onNewRepo },
      ]} />
      <IconButton label="Notifications" dot onClick={() => navigate("/")}><svg width="16" height="16" viewBox="0 0 24 24"><path d="M6 16V11a6 6 0 1 1 12 0v5l1.5 2h-15zM10 20h4" fill="none" stroke="currentColor" strokeWidth="1.8" /></svg></IconButton>
      <IconButton label="Toggle theme" onClick={onTheme}><svg width="16" height="16" viewBox="0 0 24 24"><path d="M12 3a9 9 0 1 0 9 9 7 7 0 0 1-9-9z" fill="none" stroke="currentColor" strokeWidth="1.8" /></svg></IconButton>
      <IconButton label="Demo: toggle agent features (off means absent)" onClick={toggleAgents}><svg width="16" height="16" viewBox="0 0 24 24"><rect x="5" y="7" width="14" height="11" rx="3" fill="none" stroke="currentColor" strokeWidth="1.8" /><path d="M12 3v4M9 12h.01M15 12h.01" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" /></svg></IconButton>
      <Menu label="Account menu" triggerClass="ib" trigger={<Avatar who={me} name={user.display_name} />}
        header={<><Avatar who={me} name={user.display_name} size={32} /><div style={{ minWidth: 0 }}><div style={{ fontWeight: 600 }}>{user.display_name}</div><div className="hint">@{me}{user.is_site_admin ? " · site admin" : ""}</div></div></>}
        items={[
          { id: "profile", icon: <Icon name="user" />, label: "Your profile", onSelect: () => navigate(`/${me}`) },
          { id: "settings", icon: <Icon name="user" />, label: "Settings", onSelect: () => navigate("/settings") },
          ...(user.is_site_admin ? [{ id: "admin", icon: <Icon name="admin" />, label: "Site administration", onSelect: () => navigate("/admin") }] : []),
          { id: "theme", divider: true, icon: <Icon name="moon" />, label: "Toggle theme", onSelect: onTheme },
          { id: "palette", icon: <Icon name="search" />, label: "Command palette", shortcut: "⌘K", onSelect: onPalette },
          { id: "keys", icon: <Icon name="keyboard" />, label: "Keyboard shortcuts", shortcut: "?", onSelect: () => window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" })) },
          { id: "out", divider: true, danger: true, icon: <Icon name="signout" />, label: "Sign out", onSelect: () => { void signOut().then(() => navigate("/sign-in")); } },
        ]} />
    </header>
  );
}
