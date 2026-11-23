import { Icon } from "../icons/Icon";
import { useShowAgents } from "../lib/agentFeatures";
import { repoOf } from "../lib/repoOf";
import { usePath, useNavigate } from "../router/hooks";
import { DropdownMenu, type MenuEntry } from "../components/ui/DropdownMenu";

/** The "+" create menu: New Repository, New Migration (hidden until M18), New Organization, New Issue in the current Repository, New Agent* (agent features on). */
export function PlusMenu() {
  const navigate = useNavigate();
  const path = usePath();
  const [agents] = useShowAgents();
  const ctx = repoOf(path);
  const items: MenuEntry[] = [
    { label: "New Repository", onSelect: () => navigate("/new/repo") },
    { label: "New Organization", onSelect: () => navigate("/new/org") },
  ];
  if (ctx) {
    items.push({ type: "separator" }, { label: `New Issue in ${ctx.repo}`, onSelect: () => {
      const base = `/${ctx.owner}/${ctx.repo}/issues`;
      if (path !== base) navigate(base);
      setTimeout(() => window.dispatchEvent(new Event("cwh:new-issue")), 150);
    } });
  }
  if (agents) items.push({ type: "separator" }, { label: "New Agent", onSelect: () => navigate("/agents") });
  return <DropdownMenu label="Create" align="end" triggerClassName="ib" trigger={<Icon name="plus" size={16} strokeWidth={2} />} items={items} />;
}
