export type Params = Record<string, string>;

/** Match a path against a pattern like `/:owner/:repo/issues/:n`. Returns params or null. */
export function matchPath(pattern: string, path: string): Params | null {
  const pp = pattern.split("/").filter(Boolean);
  const xp = path.split("?")[0].split("/").filter(Boolean);
  const params: Params = {};
  for (let i = 0; i < pp.length; i++) {
    const seg = pp[i];
    if (seg === "*") {
      params["*"] = xp.slice(i).join("/");
      return params;
    }
    if (xp[i] === undefined) return null;
    if (seg.startsWith(":")) params[seg.slice(1)] = decodeURIComponent(xp[i]);
    else if (seg !== xp[i]) return null;
  }
  return pp.length === xp.length ? params : null;
}
