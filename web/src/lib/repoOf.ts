const TOP = new Set(["settings", "admin", "issues", "pulls", "milestones", "explore", "new", "notifications", "runs", "agents", "leases", "setup", "sign-in", "register", "-"]);

/** `{owner, repo}` when the path is inside a Repository (`/{owner}/{repo}/…`), else null. Reserved first segments (global pages) never count as owners. */
export function repoOf(path: string): { owner: string; repo: string } | null {
  const s = path.split("/").filter(Boolean);
  return s.length >= 2 && !TOP.has(s[0]) && s[1] !== "-" ? { owner: s[0], repo: s[1] } : null;
}
