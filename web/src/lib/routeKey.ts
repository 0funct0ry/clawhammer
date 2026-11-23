/**
 * Which rail entry is active for a path: "home", "issues", "pulls", "agents", "admin", or "" when
 * no rail entry matches (owner pages, Repository pages, settings). Repository sub-sections never
 * highlight a global entry.
 */
export function railKey(path: string): string {
  const s = path.split("/").filter(Boolean);
  if (s.length === 0) return "home";
  if (s[0] === "admin") return "admin";
  if (["issues", "pulls", "agents"].includes(s[0])) return s[0];
  if (s[1] === "-" && s[2] === "agents") return "agents";
  return "";
}
