import { useState } from "react";
import { Icon } from "../../icons/Icon";
import { api } from "../../lib/api";
import type { RepoSocial } from "../../lib/repos";
import { DropdownMenu, type MenuEntry } from "../ui/DropdownMenu";

type Mode = RepoSocial["watching"];

const modes: { id: Exclude<Mode, "">; label: string }[] = [
  { id: "participating", label: "Participating and @mentions" },
  { id: "all", label: "All activity" },
  { id: "ignore", label: "Ignore" },
  { id: "custom", label: "Custom" },
];

/**
 * Watch dropdown (Participating / All / Ignore / Custom) with the watcher count. Choosing the current mode again
 * stops watching. Disabled when signed out. The menu is the in-house DropdownMenu, never a native select.
 */
export function WatchMenu({ owner, repo, watchers, mode, signedIn }: { owner: string; repo: string; watchers: number; mode: Mode; signedIn: boolean }) {
  const [cur, setCur] = useState<Mode>(mode);
  const [count, setCount] = useState(watchers);
  const path = `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/subscription`;
  const choose = async (next: Mode) => {
    const prev = { cur, count };
    const wasCounted = cur !== "" && cur !== "ignore";
    const willCount = next !== "" && next !== "ignore";
    setCur(next);
    setCount(count + (willCount ? 1 : 0) - (wasCounted ? 1 : 0));
    try {
      if (next === "") await api("DELETE", path);
      else await api("PUT", path, { mode: next });
    } catch {
      setCur(prev.cur);
      setCount(prev.count);
    }
  };
  const items: MenuEntry[] = modes.map((m) => ({ label: m.label, checked: cur === m.id, onSelect: () => choose(cur === m.id ? "" : m.id) }));
  if (!signedIn) {
    return <span title="Sign in to watch" className="inline-flex h-7 items-center gap-1.5 rounded-md border border-input px-2.5 text-xs font-semibold opacity-50"><Icon name="eye" size={14} /> Watch<span className="rounded-full bg-muted px-1.5 text-[11px]">{count}</span></span>;
  }
  return (
    <DropdownMenu label="Watch" align="end" items={items}
      triggerClassName="h-7 rounded-md border border-input bg-card px-2.5 text-xs font-semibold hover:bg-accent"
      trigger={<><Icon name="eye" size={14} />{cur && cur !== "ignore" ? "Watching" : cur === "ignore" ? "Ignoring" : "Watch"}<span className="rounded-full bg-muted px-1.5 text-[11px] text-muted-foreground">{count}</span></>} />
  );
}
