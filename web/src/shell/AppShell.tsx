import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { CommandPalette, type Command } from "../components/CommandPalette";
import { Toast } from "../components/Toast";
import { toggleAgents, useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { encodePath, repoApi, type RefDoc } from "../lib/browse";
import { startRunStream } from "../lib/runStream";
import { useTheme } from "../lib/useTheme";
import { useNavigate, usePath } from "../router/hooks";
import { BRANCHES, ORG, TREE, repoBase } from "../mock/data";
import { reloadOrgs } from "../lib/myOrgs";
import { NewOrgDialog } from "./NewOrgDialog";
import { NewRepoDialog } from "./NewRepoDialog";
import { Rail } from "./Rail";
import { ShortcutSheet } from "./ShortcutSheet";
import { TopBar } from "./TopBar";
import { useKeyboard } from "./useKeyboard";

type Mode = "palette" | "files" | "refs" | null;
const TOP = new Set(["settings", "admin", "issues", "pulls", "runs", "agents", "leases", "setup", "sign-in", "register"]);

/** `{owner, repo}` when the path is inside a Repository (`/{owner}/{repo}/…`), else null. */
export function repoOf(path: string): { owner: string; repo: string } | null {
  const s = path.split("/").filter(Boolean);
  return s.length >= 2 && !TOP.has(s[0]) && s[1] !== "-" ? { owner: s[0], repo: s[1] } : null;
}
const GO: Record<string, [string, boolean?]> = {
  h: ["/"], i: [`${repoBase}/issues`], p: [`${repoBase}/pulls`], r: [`${repoBase}/runs`], c: [repoBase],
  a: ["/agents", true], l: [`${repoBase}/leases`, true],
};

/**
 * The mockup's `.app` frame: top bar, rail, routed `<main id="main">`, and the
 * overlays (palette, file finder, ref switcher, shortcut sheet, New Repository,
 * toast). Owns the keyboard map and starts the simulated Run stream.
 */
export function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const path = usePath();
  const [agents] = useShowAgents();
  const [, toggleTheme] = useTheme();
  const [mode, setMode] = useState<Mode>(null);
  const [help, setHelp] = useState(false);
  const [create, setCreate] = useState(false);
  const [createOrg, setCreateOrg] = useState(false);
  const [dyn, setDyn] = useState<Command[] | null>(null);
  const ctx = repoOf(path);
  useEffect(() => { startRunStream(); }, []);
  // The file finder and ref switcher read the real Repository you are inside (the demo Organization keeps its mock lists).
  useEffect(() => {
    setDyn(null);
    if ((mode !== "files" && mode !== "refs") || !ctx || ctx.owner === ORG) return;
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
    if ((mode === "files" || mode === "refs") && ctx && ctx.owner !== ORG) return dyn ?? [];
    if (mode === "files") return [...TREE.filter((t) => t[0] === "f").map((t) => ({ id: t[1], group: "Files on main", label: t[1], run: () => navigate(`${repoBase}/blob/${t[1]}`) })),
      { id: "backoff", group: "Files on main", label: "internal/retry/backoff.go", run: () => navigate(`${repoBase}/blob/internal/retry/backoff.go`) }];
    if (mode === "refs") return BRANCHES.map((b) => ({ id: b.name, group: "Branches", label: b.name, run: () => navigate(`${repoBase}/tree/${b.name}`) }));
    const all: (Command & { agent?: boolean })[] = [
      { id: "h", group: "Go", label: "Home", hint: "g h", run: () => navigate("/") },
      { id: "i", group: "Go", label: "Issues", hint: "g i", run: () => navigate(`${repoBase}/issues`) },
      { id: "p", group: "Go", label: "Pull Requests", hint: "g p", run: () => navigate(`${repoBase}/pulls`) },
      { id: "r", group: "Go", label: "Runs", hint: "g r", run: () => navigate(`${repoBase}/runs`) },
      { id: "c", group: "Go", label: "Code: atlas-api", hint: "g c", run: () => navigate(repoBase) },
      { id: "hist", group: "Go", label: "History: atlas-api main", run: () => navigate(`${repoBase}/commits`) },
      { id: "file", group: "Go", label: "File: internal/retry/backoff.go", run: () => navigate(`${repoBase}/blob/internal/retry/backoff.go`) },
      { id: "a", group: "Go", label: "Agents", hint: "g a", agent: true, run: () => navigate("/agents") },
      { id: "l", group: "Go", label: "Leases", hint: "g l", agent: true, run: () => navigate(`${repoBase}/leases`) },
      { id: "pol", group: "Go", label: "Autonomy Policy: atlas-api", agent: true, run: () => navigate(`${repoBase}/settings/agents`) },
      { id: "rel", group: "Go", label: "Releases", run: () => navigate(`${repoBase}/releases`) },
      { id: "adm", group: "Go", label: "Admin", run: () => navigate("/admin") },
      { id: "j42", group: "Jump", label: "#42 Retry backoff makes one attempt fewer…", run: () => navigate(`${repoBase}/issues/42`) },
      { id: "j57", group: "Jump", label: "#57 Fix retry backoff off-by-one", run: () => navigate(`${repoBase}/pulls/57`) },
      { id: "j57t", group: "Jump", label: "#57 Trajectory", agent: true, run: () => navigate(`${repoBase}/pulls/57/trajectory`) },
      { id: "j318", group: "Jump", label: "ci #318", run: () => navigate(`${repoBase}/runs/318`) },
      { id: "jsc", group: "Jump", label: "Agent scout", agent: true, run: () => navigate("/northwind/-/agents/scout") },
      { id: "theme", group: "Action", label: "Toggle theme", run: toggleTheme },
      { id: "agents", group: "Action", label: "Toggle agent features (demo)", run: toggleAgents },
      { id: "org", group: "Action", label: "New Organization", run: () => setCreateOrg(true) },
      { id: "repo", group: "Action", label: "New Repository", run: () => setCreate(true) },
      { id: "keys", group: "Action", label: "Show keyboard shortcuts", hint: "?", run: () => setHelp(true) },
    ];
    return all.filter((c) => !c.agent || agents);
  }, [mode, agents, navigate, toggleTheme, dyn, ctx?.owner]); // eslint-disable-line react-hooks/exhaustive-deps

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
