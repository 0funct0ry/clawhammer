import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { AnsiText } from "./AnsiText";
import { buildRows, defaultCollapsed, formatLineHash, parseLineHash, type LogEntry, type LogRow, type StepInfo } from "../lib/logRows";
import { useKey } from "../lib/useKey";

const ROW = 20;
const OVERSCAN = 20;
const FALLBACK_HEIGHT = 560;

export interface LogViewProps {
  lines: LogEntry[];
  steps: StepInfo[];
  /** The Job has finished: successful Steps start collapsed. */
  complete: boolean;
  /** Lines are still arriving (shows the tail marker and enables follow). */
  streaming?: boolean;
  truncated?: boolean;
  expired?: boolean;
  /** Log line ranges of this Job's findings (M15): `n` / `p` move between them, and they get a red gutter marker. */
  failureRanges?: [number, number][];
}

/**
 * Virtualised Job log (windowed, so 100k+ lines stay cheap). Renders a collapsible section per Step with ANSI colours,
 * and supports follow mode (`f`; pauses when you scroll up, with "Jump to latest"), search (`/`, Enter / Shift+Enter),
 * line links (`#L42`, `#L10-L20`; click a number, shift-click for a range) and `n` / `p` to jump between findings (or failed Steps when the Job has none).
 * Fixed 20px rows: long lines scroll horizontally instead of wrapping.
 */
export function LogView({ lines, steps, complete, streaming, truncated, expired, failureRanges }: LogViewProps) {
  const box = useRef<HTMLDivElement>(null);
  const [collapsed, setCollapsed] = useState<Set<number>>(() => defaultCollapsed(steps, complete));
  const touched = useRef(false);
  const [scrollTop, setScrollTop] = useState(0);
  const [follow, setFollow] = useState(!!streaming);
  const [query, setQuery] = useState("");
  const [hit, setHit] = useState(0);
  const [sel, setSel] = useState<[number, number] | null>(() => parseLineHash(window.location.hash));
  const search = useRef<HTMLInputElement>(null);
  const failed = useRef(-1);
  const rangeIdx = useRef(-1);
  const jumped = useRef(false);
  const [rangePos, setRangePos] = useState(0);
  const ranges = failureRanges ?? [];
  const inFailure = (n: number) => ranges.some(([a, b]) => n >= a && n <= b);
  // a link to another line range (the failures strip uses plain `#L…` anchors) selects and scrolls to it
  useEffect(() => {
    const on = () => { const r = parseLineHash(window.location.hash); if (r) { jumped.current = false; setSel(r); } };
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);

  // collapse successful Steps when the Job completes (until the user toggles one)
  useEffect(() => { if (!touched.current) setCollapsed(defaultCollapsed(steps, complete)); }, [steps, complete]);
  // a line link opens the Step that contains it
  useEffect(() => {
    if (!sel) return;
    const l = lines.find((x) => x.n === sel[0]);
    if (l && collapsed.has(l.step)) setCollapsed((c) => { const n = new Set(c); n.delete(l.step); return n; });
  }, [sel, lines]); // eslint-disable-line react-hooks/exhaustive-deps

  const rows = useMemo(() => buildRows(lines, steps, collapsed), [lines, steps, collapsed]);
  const q = query.trim();
  const hits = useMemo(() => (q ? rows.flatMap((r, i) => (r.kind === "line" && r.entry.text.toLowerCase().includes(q.toLowerCase()) ? [i] : [])) : []), [rows, q]);

  const viewH = box.current?.clientHeight || FALLBACK_HEIGHT;
  const start = Math.max(0, Math.floor(scrollTop / ROW) - OVERSCAN);
  const end = Math.min(rows.length, Math.ceil((scrollTop + viewH) / ROW) + OVERSCAN);

  const scrollToRow = useCallback((i: number) => {
    const el = box.current;
    if (!el) return;
    el.scrollTop = Math.max(0, i * ROW - el.clientHeight / 2);
    setScrollTop(el.scrollTop);
  }, []);

  // follow: stick to the bottom as lines arrive
  useEffect(() => {
    const el = box.current;
    if (follow && el) { el.scrollTop = rows.length * ROW; setScrollTop(el.scrollTop); }
  }, [follow, rows.length]);
  // a deep link scrolls to its line once
  useEffect(() => {
    if (!sel || jumped.current) return;
    const i = rows.findIndex((r) => r.kind === "line" && r.entry.n === sel[0]);
    if (i >= 0) { jumped.current = true; setFollow(false); scrollToRow(i); }
  }, [sel, rows, scrollToRow]);

  const onScroll = () => {
    const el = box.current;
    if (!el) return;
    setScrollTop(el.scrollTop);
    if (follow && el.scrollTop + el.clientHeight < el.scrollHeight - 2 * ROW) setFollow(false);
  };
  const step = (dir: 1 | -1) => {
    if (!hits.length) return;
    const next = (hit + dir + hits.length) % hits.length;
    setHit(next);
    setFollow(false);
    scrollToRow(hits[next]);
  };
  const toggle = (idx: number) => { touched.current = true; setCollapsed((c) => { const n = new Set(c); if (!n.delete(idx)) n.add(idx); return n; }); };
  const pick = (n: number, shift: boolean) => {
    const r: [number, number] = shift && sel ? [Math.min(sel[0], n), Math.max(sel[1], n)] : [n, n];
    setSel(r);
    window.history.replaceState(null, "", formatLineHash(r));
  };

  useKey("f", () => setFollow((v) => !v));
  useKey("/", () => setTimeout(() => search.current?.focus(), 0));
  const jumpFailure = (dir: 1 | -1) => {
    if (ranges.length) {
      const next = dir === 1 ? (rangeIdx.current + 1) % ranges.length : rangeIdx.current < 0 ? ranges.length - 1 : (rangeIdx.current - 1 + ranges.length) % ranges.length;
      rangeIdx.current = next;
      setRangePos(next + 1);
      setFollow(false);
      jumped.current = false;
      setSel(ranges[next]);
      window.history.replaceState(null, "", formatLineHash(ranges[next]));
      return;
    }
    const idxs = rows.flatMap((r, i) => (r.kind === "head" && (r.conclusion === "failure" || r.conclusion === "timed_out") ? [i] : []));
    if (!idxs.length) return;
    const next = dir === 1 ? idxs.find((i) => i > failed.current) ?? idxs[0] : [...idxs].reverse().find((i) => i < failed.current) ?? idxs[idxs.length - 1];
    failed.current = next;
    setFollow(false);
    scrollToRow(next);
  };
  useKey("n", () => jumpFailure(1));
  useKey("p", () => jumpFailure(-1));

  const inSel = (n: number) => !!sel && n >= sel[0] && n <= sel[1];
  const visible: [number, LogRow][] = [];
  for (let i = start; i < end; i++) visible.push([i, rows[i]]);

  return (
    <div className="logview">
      <div className="flex items-center gap-2 border-b border-[var(--border)] px-2 py-1 text-xs">
        <input ref={search} type="search" aria-label="Search log" placeholder="Search log ( / )" value={query}
          onChange={(e) => { setQuery(e.target.value); setHit(0); }}
          onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); step(e.shiftKey ? -1 : 1); } else if (e.key === "Escape") { setQuery(""); e.currentTarget.blur(); } }}
          className="h-6 w-56 rounded border border-[var(--border)] bg-transparent px-2" />
        {q && <span aria-live="polite">{hits.length ? `${hit + 1} of ${hits.length}` : "no matches"}</span>}
        {ranges.length > 0 && <span aria-live="polite" aria-label="Failure position">{rangePos ? `${rangePos} / ${ranges.length}` : `${ranges.length} ${ranges.length === 1 ? "failure" : "failures"} ( n / p )`}</span>}
        <span className="flex-1" />
        <button type="button" aria-pressed={follow} onClick={() => setFollow((v) => !v)} className="rounded border border-[var(--border)] px-2 py-0.5">Follow ( f )</button>
      </div>
      {expired && <div role="status" className="px-3 py-2 text-xs">Logs expired: they were deleted after the retention period.</div>}
      <div className="log relative" id="logbox" role="log" aria-live="off" ref={box} onScroll={onScroll} tabIndex={0} style={{ maxHeight: "none", height: FALLBACK_HEIGHT, overflow: "auto", padding: 0 }}>
        <div style={{ height: rows.length * ROW + (streaming ? ROW : 0), position: "relative", minWidth: "max-content" }}>
          {visible.map(([i, r]) => (
            <div key={r.kind === "head" ? `h${r.step}` : `l${r.entry.n}`} className={`ln ${r.kind === "line" && inSel(r.entry.n) ? "sel" : ""}`} id={r.kind === "line" ? `L${r.entry.n}` : undefined}
              data-failure={r.kind === "line" && inFailure(r.entry.n) ? "true" : undefined}
              style={{ position: "absolute", top: i * ROW, height: ROW, left: 0, right: 0, whiteSpace: "pre", ...(r.kind === "line" && inFailure(r.entry.n) ? { boxShadow: "inset 3px 0 0 var(--destructive)" } : {}) }}>
              {r.kind === "head" ? (
                <button type="button" className="step w-full text-left" aria-expanded={!r.collapsed} onClick={() => toggle(r.step)}>
                  {r.collapsed ? "▸" : "▾"} {r.name} <span className="dim">{r.conclusion || r.status}{r.ignored ? " (ignored)" : ""} · {r.count} lines</span>
                </button>
              ) : (
                <>
                  <button type="button" className="no" aria-label={`Line ${r.entry.n}`} onClick={(e) => pick(r.entry.n, e.shiftKey)}>{r.entry.n}</button>
                  <span className={`tx ${r.entry.stream === "stderr" ? "e" : ""}`}><AnsiText text={r.entry.text} mark={q || undefined} /></span>
                </>
              )}
            </div>
          ))}
          {streaming && <div className="ln" style={{ position: "absolute", top: rows.length * ROW, height: ROW }}><span className="no" /><span className="tx y">▍ streaming…</span></div>}
        </div>
      </div>
      {!follow && streaming && (
        <button type="button" onClick={() => setFollow(true)} className="mt-1 rounded border border-[var(--border)] px-2 py-0.5 text-xs">Jump to latest</button>
      )}
      {truncated && <div role="status" className="px-3 py-2 text-xs">This log was truncated at the size limit; later lines were dropped.</div>}
    </div>
  );
}
