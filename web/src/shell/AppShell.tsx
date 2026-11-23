import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { CommandPalette, type Command } from "../components/CommandPalette";
import { Toast } from "../components/Toast";
import { toggleAgents, useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { encodePath, repoApi, type RefDoc } from "../lib/browse";
import { useUser } from "../lib/session";
import { useTheme } from "../lib/useTheme";
import { useNavigate, usePath } from "../router/hooks";
import { reloadOrgs } from "../lib/myOrgs";
import { NewOrgDialog } from "./NewOrgDialog";
import { NewRepoDialog } from "./NewRepoDialog";
import { Rail } from "./Rail";
import { ShortcutSheet } from "./ShortcutSheet";
import { TopBar } from "./TopBar";
import { useKeyboard } from "./useKeyboard";

type Mode = "palette" | "files" | "refs" | null;
const TOP = new Set(["settings", "admin", "issues", "pulls", "runs", "agents", "leases", "setup", "sign-in", "register", "-"]);

/** `{owner, repo}` when the path is inside a Repository (`/{owner}/{repo}/…`), else null. */
export function repoOf(path: string): { owner: string; repo: string } | null {
  const s = path.split("/").filter(Boolean);
  return s.length >= 2 && !TOP.has(s[0]) && s[1] !== "-" ? { owner: s[0], repo: s[1] } : null;
}
const GO: Record<string, [string, boolean?]> = {
  h: ["/"], i: ["/issues"], p: ["/pulls"], r: ["/runs"], a: ["/agents", true], l: ["/leases", true],
};

/**
 * The mockup's `.app` frame: top bar, rail, routed `<main id="main">`, and the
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

  const commands = useMemo<Command[]>(() => {
    if (mode === "files" || mode === "refs") return dyn ?? [];
    const all: (Command & { agent?: boolean })[] = [
      { id: "h", group: "Go", label: "Home", hint: "g h", run: () => navigate("/") },
      { id: "i", group: "Go", label: "Issues", hint: "g i", run: () => navigate("/issues") },
      { id: "p", group: "Go", label: "Pull Requests", hint: "g p", run: () => navigate("/pulls") },
      { id: "r", group: "Go", label: "Runs", hint: "g r", run: () => navigate("/runs") },
      ...(ctx ? [{ id: "c", group: "Go", label: `Code: ${ctx.owner}/${ctx.repo}`, hint: "g c", run: () => navigate(`/${ctx.owner}/${ctx.repo}`) },
        { id: "hist", group: "Go", label: `History: ${ctx.owner}/${ctx.repo}`, run: () => navigate(`/${ctx.owner}/${ctx.repo}/commits`) }] : []),
      { id: "a", group: "Go", label: "Agents", hint: "g a", agent: true, run: () => navigate("/agents") },
      { id: "l", group: "Go", label: "Leases", hint: "g l", agent: true, run: () => navigate("/leases") },
      ...(user?.is_site_admin ? [{ id: "adm", group: "Go", label: "Site administration", run: () => navigate("/admin") }] : []),
      { id: "theme", group: "Action", label: "Toggle theme", run: toggleTheme },
      ...(import.meta.env.DEV ? [{ id: "agents", group: "Action", label: "Toggle agent features (demo)", run: toggleAgents }] : []),
      { id: "org", group: "Action", label: "New Organization", run: () => setCreateOrg(true) },
      { id: "repo", group: "Action", label: "New Repository", run: () => setCreate(true) },
      { id: "keys", group: "Action", label: "Show keyboard shortcuts", hint: "?", run: () => setHelp(true) },
    ];
    return all.filter((c) => !c.agent || agents);
  }, [mode, agents, navigate, toggleTheme, dyn, ctx?.owner, ctx?.repo, user?.is_site_admin]); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="app">
      <TopBar onPalette={() => setMode("palette")} onNewRepo={() => setCreate(true)} onNewOrg={() => setCreateOrg(true)} onTheme={toggleTheme} />
      <Rail />
      <main id="main">{children}</main>
      <CommandPalette open={mode !== null} commands={commands} onClose={() => setMode(null)} placeholder={mode === "files" ? "Find a file…" : mode === "refs" ? "Switch branch or tag…" : undefined} />
      <ShortcutSheet open={help} onClose={() => setHelp(false)} />
      <NewRepoDialog open={create} onClose={() => setCreate(false)} />
      <NewOrgDialog open={createOrg} onClose={() => setCreateOrg(false)} onCreated={() => void reloadOrgs()} />
      <Toast />
    </div>
  );
}
