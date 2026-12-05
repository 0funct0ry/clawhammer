/** Autonomy Policy types, defaults handling and a small TOML codec for the policy document (SPEC §14.3). */

export interface PolicyDoc {
  tier?: "off" | "suggest" | "act";
  branches?: { own_prefix?: string; push_allow?: string[] };
  paths?: { allow?: string[]; protected?: string[]; deny?: string[] };
  require?: { plan_before_code?: boolean; issue_lease?: boolean; generated_by_trailer?: boolean; human_approval_on_merge?: boolean; plan_auto_approve_lines?: number };
  merge?: { allowed?: boolean; strategies?: string[]; max_changed_lines?: number };
  runs?: { trigger?: boolean; secrets?: boolean };
  quota?: { api_calls_per_hour?: number; pushes_per_hour?: number; runner_minutes_per_day?: number; concurrent_runs?: number; open_prs?: number };
  runaway?: { same_failure_streak?: number; action?: string };
  overrides?: ({ agents: string[] } & Omit<PolicyDoc, "overrides">)[];
}

/** GET /repos/{o}/{r}/policy: the stored document text, its version (ETag) and the merged result. */
export interface PolicyResponse { scope: string; version: number; document: string; effective: PolicyDoc; defaults: PolicyDoc; updated_by?: string }

export const TIERS: { id: "off" | "suggest" | "act"; label: string; hint: string }[] = [
  { id: "off", label: "Off", hint: "read only" },
  { id: "suggest", label: "Suggest", hint: "own branches, draft Pull Requests" },
  { id: "act", label: "Act", hint: "push to allowed paths, mark ready, merge when allowed" },
];

export const QUOTA_LABELS: Record<string, string> = {
  api_calls_per_hour: "API calls per hour", pushes_per_hour: "Pushes per hour", runner_minutes_per_day: "Runner minutes per day",
  concurrent_runs: "Concurrent Runs", open_prs: "Open Pull Requests",
};

export const EXPLAIN_ACTIONS = ["push", "pr.open", "pr.ready", "merge", "run.trigger"] as const;

type Json = string | number | boolean | Json[] | { [k: string]: Json };

const isObj = (v: unknown): v is Record<string, Json> => typeof v === "object" && v !== null && !Array.isArray(v);

/** Keeps only the keys of `doc` whose value differs from `base`, so saving a form stores overrides, not a copy of the defaults. */
export function diffFromDefaults(doc: Json, base: Json | undefined): Json | undefined {
  if (isObj(doc)) {
    const out: Record<string, Json> = {};
    for (const [k, v] of Object.entries(doc)) {
      const d = diffFromDefaults(v, isObj(base) ? base[k] : undefined);
      if (d !== undefined) out[k] = d;
    }
    return Object.keys(out).length ? out : undefined;
  }
  return JSON.stringify(doc) === JSON.stringify(base) ? undefined : doc;
}

/** Splits a textarea into trimmed, non-empty lines. */
export const lines = (s: string) => s.split("\n").map((l) => l.trim()).filter(Boolean);

// ---- TOML ----------------------------------------------------------------------------------------------

function quote(s: string) { return JSON.stringify(s); }
function scalar(v: Json): string {
  if (Array.isArray(v)) return `[${v.map(scalar).join(", ")}]`;
  return typeof v === "string" ? quote(v) : String(v);
}

/** Renders a policy document as TOML: scalars first, then tables, then `[[overrides]]`. */
export function toToml(doc: PolicyDoc): string {
  const out: string[] = [];
  const emit = (name: string, o: Record<string, Json>, array = false) => {
    if (out.length) out.push("");
    out.push(array ? `[[${name}]]` : `[${name}]`);
    for (const [k, v] of Object.entries(o)) if (!isObj(v)) out.push(`${k} = ${scalar(v)}`);
    for (const [k, v] of Object.entries(o)) if (isObj(v)) emit(`${name}.${k}`, v);
  };
  const top = doc as Record<string, Json>;
  for (const [k, v] of Object.entries(top)) if (!isObj(v) && k !== "overrides") out.push(`${k} = ${scalar(v)}`);
  for (const [k, v] of Object.entries(top)) if (isObj(v)) emit(k, v);
  for (const o of (top.overrides as Record<string, Json>[] | undefined) ?? []) emit("overrides", o, true);
  return out.join("\n") + (out.length ? "\n" : "");
}

/** Parses the TOML subset toToml writes (tables, `[[overrides]]`, strings, numbers, booleans, arrays, # comments). Throws `line N: …`. */
export function fromToml(text: string): PolicyDoc {
  const root: Record<string, Json> = {};
  let cur = root;
  const lns = text.split("\n");
  const fail = (i: number, m: string): never => { throw new Error(`line ${i + 1}: ${m}`); };
  const value = (src: string, i: number): Json => {
    const s = src.trim();
    if (s === "true" || s === "false") return s === "true";
    if (/^-?\d+(\.\d+)?$/.test(s)) return Number(s);
    if (s.startsWith('"')) { try { return JSON.parse(s) as string; } catch { return fail(i, "bad string"); } }
    if (s.startsWith("[") && s.endsWith("]")) {
      const inner = s.slice(1, -1).trim();
      if (!inner) return [];
      const items: string[] = [];
      let depth = 0, inStr = false, start = 0;
      for (let k = 0; k < inner.length; k++) {
        const c = inner[k]!;
        if (c === '"' && inner[k - 1] !== "\\") inStr = !inStr;
        else if (!inStr && c === "[") depth++;
        else if (!inStr && c === "]") depth--;
        else if (!inStr && c === "," && depth === 0) { items.push(inner.slice(start, k)); start = k + 1; }
      }
      items.push(inner.slice(start));
      return items.filter((x) => x.trim()).map((x) => value(x, i));
    }
    return fail(i, `cannot read value ${s}`);
  };
  const stripComment = (l: string) => {
    let inStr = false;
    for (let k = 0; k < l.length; k++) {
      if (l[k] === '"' && l[k - 1] !== "\\") inStr = !inStr;
      if (!inStr && l[k] === "#") return l.slice(0, k);
    }
    return l;
  };
  const table = (path: string[], array: boolean, i: number) => {
    let node = root;
    path.forEach((p, idx) => {
      const last = idx === path.length - 1;
      if (last && array) {
        const list = (node[p] ??= []) as Json[];
        if (!Array.isArray(list)) fail(i, `${p} is not an array`);
        const t: Record<string, Json> = {};
        list.push(t);
        node = t;
      } else {
        let next = node[p];
        if (Array.isArray(next)) next = next[next.length - 1];
        if (next === undefined) next = node[p] = {};
        if (!isObj(next)) return fail(i, `${p} is not a table`);
        node = next;
      }
    });
    cur = node;
  };
  for (let i = 0; i < lns.length; i++) {
    const l = stripComment(lns[i]!).trim();
    if (!l) continue;
    const arr = /^\[\[([\w.-]+)\]\]$/.exec(l);
    const tab = /^\[([\w.-]+)\]$/.exec(l);
    if (arr) { table(arr[1]!.split("."), true, i); continue; }
    if (tab) { table(tab[1]!.split("."), false, i); continue; }
    const eq = l.indexOf("=");
    if (eq < 1) fail(i, "expected key = value");
    const key = l.slice(0, eq).trim();
    if (!/^[\w-]+$/.test(key)) fail(i, `bad key ${key}`);
    let rest = l.slice(eq + 1);
    while (rest.trim().startsWith("[") && !balanced(rest) && i + 1 < lns.length) rest += " " + stripComment(lns[++i]!); // multi-line arrays
    cur[key] = value(rest, i);
  }
  return root as PolicyDoc;
}

function balanced(s: string) {
  let d = 0, inStr = false;
  for (let k = 0; k < s.length; k++) {
    if (s[k] === '"' && s[k - 1] !== "\\") inStr = !inStr;
    else if (!inStr && s[k] === "[") d++;
    else if (!inStr && s[k] === "]") d--;
  }
  return d === 0;
}

const TOP = ["tier", "branches", "paths", "require", "merge", "runs", "quota", "runaway", "overrides"];

/** Client-side check of a parsed document; the server validates again. Returns an error message or "". */
export function validatePolicy(doc: PolicyDoc): string {
  for (const k of Object.keys(doc)) if (!TOP.includes(k)) return `unknown key "${k}"`;
  if (doc.tier !== undefined && !["off", "suggest", "act"].includes(doc.tier)) return 'tier must be "off", "suggest" or "act"';
  if (doc.runaway?.action !== undefined && doc.runaway.action !== "pause") return 'runaway.action must be "pause"';
  for (const [name, list] of Object.entries({ ...(doc.paths ?? {}), push_allow: doc.branches?.push_allow })) {
    if (list !== undefined && !(Array.isArray(list) && list.every((x) => typeof x === "string"))) return `${name} must be a list of patterns`;
  }
  for (const o of doc.overrides ?? []) if (!Array.isArray(o.agents)) return "each override needs an agents list";
  return "";
}
