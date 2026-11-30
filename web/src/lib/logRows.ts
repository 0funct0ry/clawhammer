/** One stored log line (server wire form). */
export interface LogEntry { n: number; step: number; ts: string; stream: "stdout" | "stderr"; text: string }
/** The Step data the log view needs for its section headers. */
export interface StepInfo { idx: number; name: string; status: string; conclusion: string; ignored?: boolean }

export type LogRow =
  | { kind: "head"; step: number; name: string; status: string; conclusion: string; count: number; collapsed: boolean; ignored: boolean }
  | { kind: "line"; entry: LogEntry };

/** Groups lines under their Step (Set up job = -1 first), omitting the lines of collapsed Steps. */
export function buildRows(lines: LogEntry[], steps: StepInfo[], collapsed: ReadonlySet<number>): LogRow[] {
  const by = new Map<number, LogEntry[]>();
  for (const l of lines) {
    const a = by.get(l.step);
    if (a) a.push(l); else by.set(l.step, [l]);
  }
  // Set up job first, the Steps in order, and the synthetic "Service logs" section (step -2) last.
  const order = [...new Set([...(by.has(-1) ? [-1] : []), ...steps.map((s) => s.idx), ...[...by.keys()].filter((k) => k !== -2 && k !== -3)])].sort((a, b) => a - b);
  if (by.has(-2)) order.push(-2);
  if (by.has(-3)) order.push(-3); // "Collect reports" (M15)
  const info = new Map(steps.map((s) => [s.idx, s]));
  const rows: LogRow[] = [];
  for (const idx of order) {
    const s = info.get(idx);
    const ls = by.get(idx) ?? [];
    if (!ls.length && (!s || s.status === "pending")) continue;
    const isCollapsed = collapsed.has(idx);
    rows.push({ kind: "head", step: idx, name: idx === -1 ? "Set up job" : idx === -2 ? "Service logs" : idx === -3 ? "Collect reports" : s?.name ?? `Step ${idx + 1}`, status: s?.status ?? "completed",
      conclusion: s?.conclusion ?? "", count: ls.length, collapsed: isCollapsed, ignored: !!s?.ignored });
    if (!isCollapsed) for (const entry of ls) rows.push({ kind: "line", entry });
  }
  return rows;
}

/** Steps that start collapsed: successful (or skipped) ones once the Job is complete. */
export function defaultCollapsed(steps: StepInfo[], jobComplete: boolean): Set<number> {
  const c = new Set<number>();
  if (!jobComplete) return c;
  c.add(-1);
  for (const s of steps) if (s.conclusion === "success" || s.conclusion === "skipped") c.add(s.idx);
  return c;
}

/** Parses `#L42` or `#L10-L20` into an inclusive range, or null. */
export function parseLineHash(hash: string): [number, number] | null {
  const m = /^#L(\d+)(?:-L(\d+))?$/.exec(hash);
  if (!m) return null;
  const a = Number(m[1]), b = m[2] ? Number(m[2]) : a;
  return a <= b ? [a, b] : [b, a];
}

/** Formats an inclusive range as `#L42` or `#L10-L20`. */
export function formatLineHash([a, b]: [number, number]): string {
  return a === b ? `#L${a}` : `#L${a}-L${b}`;
}
