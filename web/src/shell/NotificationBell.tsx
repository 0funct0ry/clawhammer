import { useEffect, useState } from "react";
import { Icon } from "../icons/Icon";
import { api } from "../lib/api";
import { badgeText, useUnreadCount, type Notification } from "../lib/notifications";
import { DropdownMenu, type MenuEntry } from "../components/ui/DropdownMenu";
import { useNavigate } from "../router/hooks";

/**
 * Top-bar bell for every signed-in User: an unread badge (hidden at 0, capped at "99+") and a dropdown with the
 * latest five unread notifications plus "View all notifications". The list loads when the count changes.
 */
export function NotificationBell() {
  const navigate = useNavigate();
  const { count } = useUnreadCount();
  const [items, setItems] = useState<Notification[]>([]);
  useEffect(() => {
    api<{ items: Notification[] }>("GET", "/user/notifications?state=unread&limit=5").then((r) => setItems(r.items), () => undefined);
  }, [count]);
  const badge = badgeText(count);
  const entries: MenuEntry[] = [
    { type: "label", label: "Notifications" },
    ...(items.length === 0 ? [{ label: "You're all caught up", onSelect: () => navigate("/notifications"), disabled: true } as MenuEntry] : items.map((n): MenuEntry => ({ label: n.title, onSelect: () => navigate(n.url) }))),
    { type: "separator" },
    { label: "View all notifications", onSelect: () => navigate("/notifications") },
  ];
  return (
    <DropdownMenu label={badge ? `Notifications, ${badge} unread` : "Notifications"} align="end" triggerClassName="ib relative"
      trigger={<><Icon name="bell" size={16} />{badge && <span aria-hidden="true" className="absolute -right-1 -top-1 min-w-4 rounded-full bg-primary px-1 text-center text-[10px] font-bold leading-4 text-primary-foreground">{badge}</span>}</>}
      items={entries} menuClassName="w-80" />
  );
}
