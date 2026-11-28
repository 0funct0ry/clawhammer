import { Avatar } from "../components/ui/Avatar";
import { Icon } from "../icons/Icon";
import { DropdownMenu } from "../components/ui/DropdownMenu";
import { useMyOrgs } from "../lib/myOrgs";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";

/** "Dashboard context" menu: switch the dashboard between you (`me`) and one of your Organizations, or start a new Organization. `value` is `me` or an Organization slug. */
export function ContextSwitcher({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const user = useUser();
  const orgs = useMyOrgs();
  const navigate = useNavigate();
  const name = value === "me" ? user?.display_name || user?.username || "me" : value;
  return (
    <DropdownMenu label="Dashboard context" triggerClassName="rounded-md border border-border bg-card px-2.5 py-1.5 font-semibold inline-flex items-center gap-2" trigger={<><Avatar name={name} kind={value === "me" ? "user" : "org"} size="sm" />{name}<Icon name="chevron" size={12} /></>} items={[
      { type: "label", label: "Switch dashboard context" },
      { label: user?.username ?? "me", checked: value === "me", onSelect: () => onChange("me") },
      ...orgs.map((o) => ({ label: o.slug, checked: value === o.slug, onSelect: () => onChange(o.slug) })),
      { type: "separator" as const },
      { label: "New Organization", onSelect: () => navigate("/new/org") },
    ]} />
  );
}
