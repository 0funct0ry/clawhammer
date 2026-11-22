/** Which rail entry is active for a path (mockup `rail(active)`). */
export function railKey(path: string): string {
  const s = path.split("/").filter(Boolean);
  if (s.length === 0) return "home";
  if (s[0] === "admin") return "admin";
  if (["issues", "pulls", "runs", "agents"].includes(s[0])) return s[0];
  if (s[1] === "-" && s[2] === "agents") return "agents";
  if (s.length === 1) return "repo";
  const sec = s[2];
  if (!sec || ["tree", "blob", "blame", "commits", "commit", "compare", "branches", "tags", "settings"].includes(sec)) return "repo";
  return ({ issues: "issues", pulls: "pulls", runs: "runs", releases: "releases", leases: "leases" } as Record<string, string>)[sec] ?? "repo";
}
