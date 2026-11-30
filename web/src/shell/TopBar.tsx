import { lazy, Suspense } from "react";
import { Icon } from "../icons/Icon";
import { IconButton } from "../components/IconButton";
import { Kbd } from "../components/Kbd";
import { Brand } from "../icons/Brand";
import { toggleAgents } from "../lib/agentFeatures";
import { useUser } from "../lib/session";
const NotificationBell = lazy(() => import("./NotificationBell").then((m) => ({ default: m.NotificationBell })));
import { Link } from "../router/Link";
import { AvatarMenu } from "./AvatarMenu";
import { NavLinks } from "./NavLinks";
import { PlusMenu } from "./PlusMenu";

/**
 * Glass sticky top bar (52 px): brand, NavLinks, the ⌘K search box that opens the palette, "+" menu and avatar menu.
 * The bell (every signed-in User) shows the unread badge and a dropdown of the latest notifications; the agent demo toggle exists in dev builds only.
 */
export function TopBar({ onPalette, onTheme }: { onPalette: () => void; onTheme: () => void }) {
  const user = useUser();
  if (!user) return null;
  return (
    <header className="top">
      <Link to="/" className="brand" aria-label="clawhammer home" style={{ color: "var(--foreground)", textDecoration: "none" }}><Brand />clawhammer</Link>
      <NavLinks />
      <div className="sp" />
      <div className="search" role="button" tabIndex={0} aria-label="Search or jump to" onClick={onPalette} onKeyDown={(e) => e.key === "Enter" && onPalette()}>
        <svg width="14" height="14" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7" fill="none" stroke="currentColor" strokeWidth="2" /><path d="m20 20-3.5-3.5" stroke="currentColor" strokeWidth="2" /></svg>
        <span>Search or jump to…</span><Kbd>⌘K</Kbd>
      </div>
      <Suspense fallback={<Link to="/notifications" className="ib" aria-label="Notifications" title="Notifications"><Icon name="bell" size={16} /></Link>}><NotificationBell /></Suspense>
      {import.meta.env.DEV && <IconButton label="Demo: toggle agent features (off means absent)" onClick={toggleAgents}><svg width="16" height="16" viewBox="0 0 24 24"><rect x="5" y="7" width="14" height="11" rx="3" fill="none" stroke="currentColor" strokeWidth="1.8" /><path d="M12 3v4M9 12h.01M15 12h.01" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" /></svg></IconButton>}
      <PlusMenu />
      <AvatarMenu onTheme={onTheme} />
    </header>
  );
}
