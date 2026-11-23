import { useEffect, useState } from "react";
import type { Command } from "../components/CommandPalette";
import { api } from "./api";
import type { Repo } from "./repos";
import type { Issue } from "./issues";

const KEY = "cwh-recent";
type Recent = { label: string; to: string };
const readRecent = (): Recent[] => { try { return JSON.parse(localStorage.getItem(KEY) ?? "[]") as Recent[]; } catch { return []; } };
/** Remember a jump target (newest first, max 5) for the palette's "Recent" group. */
export function pushRecent(r: Recent) {
  try { localStorage.setItem(KEY, JSON.stringify([r, ...readRecent().filter((x) => x.to !== r.to)].slice(0, 5))); } catch { /* storage unavailable */ }
}

/**
 * Palette "Jump to" results: Repositories (GET /explore/repos) and Issues/Pull Requests (GET /search/issues) matching `q`,
 * debounced, plus a "Search Explore" action; with an empty query it returns the recent jumps instead.
 */
export function useJump(q: string, active: boolean, go: (to: string) => void): Command[] {
  const [hits, setHits] = useState<Recent[]>([]);
  useEffect(() => {
    const text = q.trim();
    if (!active || text.length < 2) { setHits([]); return; }
    let live = true;
    const t = setTimeout(() => {
      Promise.all([
        api<{ repos: Repo[] }>("GET", `/explore/repos?q=${encodeURIComponent(text)}&limit=5`).catch(() => ({ repos: [] as Repo[] })),
        api<{ issues: Issue[] }>("GET", `/search/issues?q=${encodeURIComponent(text)}&limit=5`).catch(() => ({ issues: [] as Issue[] })),
      ]).then(([r, i]) => live && setHits([
        ...r.repos.map((x) => ({ label: `${x.owner}/${x.name}`, to: `/${x.owner}/${x.name}` })),
        ...i.issues.map((x) => ({ label: `${x.owner}/${x.repo}#${x.number} ${x.title}`, to: `/${x.owner}/${x.repo}/${x.kind === "pr" ? "pulls" : "issues"}/${x.number}` })),
      ]));
    }, 200);
    return () => { live = false; clearTimeout(t); };
  }, [q, active]);
  if (!active) return [];
  const text = q.trim();
  const mk = (h: Recent, group: string): Command => ({ id: `${group}:${h.to}`, group, label: h.label, always: true, run: () => { pushRecent(h); go(h.to); } });
  if (text.length < 2) return readRecent().map((h) => mk(h, "Recent"));
  return [...hits.map((h) => mk(h, "Jump to")), { id: "explore-q", group: "Jump to", label: `Search Explore for “${text}”`, always: true, run: () => go(`/explore/repos?q=${encodeURIComponent(text)}`) }];
}
