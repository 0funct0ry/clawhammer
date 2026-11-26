import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { CommandPalette, type Command } from "../components/CommandPalette";
import { Toast } from "../components/Toast";
import { toggleAgents, useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { encodePath, repoApi, type RefDoc } from "../lib/browse";
import { useUser } from "../lib/session";
import { useJump } from "../lib/useJump";
import { useTheme } from "../lib/useTheme";
import { useNavigate, usePath } from "../router/hooks";
import { reloadOrgs } from "../lib/myOrgs";
import { NewOrgDialog } from "./NewOrgDialog";
import { Footer } from "../components/layout/Footer";
import { repoOf } from "../lib/repoOf";
import { NewRepoDialog } from "./NewRepoDialog";
import { ShortcutSheet } from "./ShortcutSheet";
import { TopBar } from "./TopBar";
import { useKeyboard } from "./useKeyboard";

type Mode = "palette" | "files" | "refs" | null;
export { repoOf };
const GO: Record<string, [string, boolean?]> = {
  h: ["/"], i: ["/issues"], p: ["/pulls"], m: ["/milestones"], s: ["/settings"], e: ["/explore/repos"], r: ["/runs"], a: ["/agents", true], l: ["/leases", true],
};

/**
 * The mockup's `.app` frame: top bar, routed `<main id="main">`, and the
 * overlays (palette, file finder, ref switcher, shortcut sheet, New Repository,
 * toast). Owns the keyboard map.
 */
export function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const path = usePath();
  const [agents] = useShowAgents();
  const user = useUser();
  const [, toggleTheme] = useTheme();
  const [mode, setMode] = useState<Mode>(null);
  const [help, setHelp] = useState(false);
  const [create, setCreate] = useState(false);
  const [createOrg, setCreateOrg] = useState(false);
  const [pq, setPq] = useState("");
  const [dyn, setDyn] = useState<Command[] | null>(null);
  const ctx = repoOf(path);
  // The file finder and ref switcher read the real Repository you are inside.
  useEffect(() => {
    setDyn(null);
    if ((mode !== "files" && mode !== "refs") || !ctx) return;
    const b = `/${ctx.owner}/${ctx.repo}`;
    let live = true;
    if (mode === "files") {
      api<{ files: string[] }>("GET", `${repoApi(ctx.owner, ctx.repo)}/files/`).then((r) => live && setDyn(r.files.map((f) => ({ id: f, group: "Files", label: f, run: () => navigate(`${b}/blob/HEAD/${encodePath(f)}`) })))).catch(() => live && setDyn([]));
    } else {
      Promise.all([api<{ items: RefDoc[] }>("GET", `${repoApi(ctx.owner, ctx.repo)}/refs/branches`), api<{ items: RefDoc[] }>("GET", `${repoApi(ctx.owner, ctx.repo)}/refs/tags`)])
        .then(([br, tg]) => live && setDyn([...br.items.map((r) => ({ id: `b:${r.name}`, group: "Branches", label: r.name, run: () => navigate(`${b}/tree/${encodePath(r.name)}`) })), ...tg.items.map((r) => ({ id: `t:${r.name}`, group: "Tags", label: r.name, run: () => navigate(`${b}/tree/${encodePath(r.name)}`) }))]))
        .catch(() => live && setDyn([]));
    }
    return () => { live = false; };
  }, [mode]); // eslint-disable-line react-hooks/exhaustive-deps
  const close = useCallback(() => { setMode(null); setHelp(false); }, []);
  const go = (k: string) => { if (k === "c" && ctx) { navigate(`/${ctx.owner}/${ctx.repo}`); return; } const t = GO[k]; if (t && (!t[1] || agents)) navigate(t[0]); };

  useKeyboard({ palette: () => setMode("palette"), help: () => setHelp(true), close, go, fileFinder: () => setMode("files"), refSwitcher: () => setMode("refs") }, path);

  const jump = useJump(pq, mode === "palette", navigate);
  const commands = useMemo<Command[]>(() => {
    if (mode === "files" || mode === "refs") return dyn ?? [];
    const all: (Command & { agent?: boolean })[] = [
      { id: "h", group: "Go to", label: "Home", hint: "g h", run: () => navigate("/") },
      { id: "i", group: "Go to", label: "Issues", hint: "g i", run: () => navigate("/issues") },
      { id: "p", group: "Go to", label: "Pull Requests", hint: "g p", run: () => navigate("/pulls") },
      { id: "m", group: "Go to", label: "Milestones", hint: "g m", run: () => navigate("/milestones") },
      { id: "s", group: "Go to", label: "Settings", hint: "g s", run: () => navigate("/settings") },
      { id: "e", group: "Go to", label: "Explore", hint: "g e", run: () => navigate("/explore/repos") },
      { id: "r", group: "Go to", label: "Runs", hint: "g r", run: () => navigate("/runs") },
      ...(ctx ? [{ id: "c", group: "Go to", label: `Code: ${ctx.owner}/${ctx.repo}`, hint: "g c", run: () => navigate(`/${ctx.owner}/${ctx.repo}`) },
        { id: "hist", group: "Go to", label: `History: ${ctx.owner}/${ctx.repo}`, run: () => navigate(`/${ctx.owner}/${ctx.repo}/commits`) }] : []),
      ...(user?.is_site_admin ? [{ id: "adm", group: "Go to", label: "Site administration", run: () => navigate("/admin") }] : []),
      { id: "a", group: "Agents", label: "Agents", hint: "g a", agent: true, run: () => navigate("/agents") },
      { id: "l", group: "Agents", label: "Leases", hint: "g l", agent: true, run: () => navigate("/leases") },
      { id: "theme", group: "Actions", label: "Toggle theme", run: toggleTheme },
      ...(import.meta.env.DEV ? [{ id: "agents", group: "Actions", label: "Toggle agent features (demo)", run: toggleAgents }] : []),
      { id: "org", group: "Actions", label: "New Organization", run: () => setCreateOrg(true) },
      { id: "repo", group: "Actions", label: "New Repository", run: () => setCreate(true) },
      { id: "newrepo", group: "Actions", label: "New Repository (full page)", run: () => navigate("/new/repo") },
      { id: "keys", group: "Actions", label: "Show keyboard shortcuts", hint: "?", run: () => setHelp(true) },
    ];
    return [...all.filter((c) => !c.agent || agents), ...jump];
  }, [mode, jump, agents, navigate, toggleTheme, dyn, ctx?.owner, ctx?.repo, user?.is_site_admin]); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="app">
      <TopBar onPalette={() => setMode("palette")} onTheme={toggleTheme} />
      <main id="main"><div className="flex min-h-full flex-col"><div className="flex-1">{children}</div><Footer /></div></main>
      <CommandPalette open={mode !== null} commands={commands} onQuery={setPq} onClose={() => setMode(null)} placeholder={mode === "files" ? "Find a file…" : mode === "refs" ? "Switch branch or tag…" : undefined} />
      <ShortcutSheet open={help} onClose={() => setHelp(false)} />
      <NewRepoDialog open={create} onClose={() => setCreate(false)} />
      <NewOrgDialog open={createOrg} onClose={() => setCreateOrg(false)} onCreated={() => void reloadOrgs()} />
      <Toast />
    </div>
  );
}
