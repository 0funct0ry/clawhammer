import { useRef, useState } from "react";
import { Button } from "../components/Button";
import { DiffView } from "../components/DiffView";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useKey } from "../lib/useKey";
import { Link } from "../router/Link";
import { DIFF1, DIFF2, repoBase } from "../mock/data";

/** PR Files tab (mockup): unified/split toggle, Review changes, two file diffs with Sarah's suggestion thread and the CI failure annotation inline. `[` / `]` jump between files. */
export function PrFiles() {
  const [split, setSplit] = useState(false);
  const [viewed, setViewed] = useState<Record<string, boolean>>({});
  const refs = useRef<(HTMLDivElement | null)[]>([]);
  const cur = useRef(0);
  const jump = (d: number) => { cur.current = Math.max(0, Math.min(1, cur.current + d)); refs.current[cur.current]?.scrollIntoView?.({ block: "start" }); };
  useKey("]", () => jump(1));
  useKey("[", () => jump(-1));
  const thread = (n: number | "") => n === 15 && (
    <div className="thread">
      <div className="cm"><div className="row"><Who k="sarah" /><span className="hint">reviewed 12 min ago</span></div><div style={{ marginTop: 6 }}>Tighter wording, and say it in terms callers use:</div>
        <div className="sugg"><div style={{ background: "var(--del)" }}>- // MaxAttempts &lt;= 1 means a single attempt with no retry.</div><div style={{ background: "var(--add)" }}>+ // A MaxAttempts of 0 or 1 means fn runs once and is never retried.</div></div>
        <div className="row" style={{ marginTop: 8 }}><Button sm onClick={() => toast("Suggestion added to batch (1)")}>Add suggestion to batch</Button><Button sm onClick={() => toast("Thread resolved")}>Resolve</Button></div></div>
      <div className="cm"><div className="row"><Who k="scout" /><span className="hint">replied 9 min ago</span></div><div style={{ marginTop: 4 }}>Agreed. Will apply with the next push; it stays within Plan r2 scope.</div></div>
    </div>
  );
  const annot = (n: number | "") => n === 11 && (
    <div className="annot"><b style={{ color: "var(--err)" }}>ci / test (go 1.22)</b> <span className="hint">go-test, new in this PR</span><br /><code>backoff_test.go:11: undefined: slices.Repeat</code>
      <div className="hint" style={{ marginTop: 3 }}>slices.Repeat was added in Go 1.23; the matrix still builds with 1.22. <Link to={`${repoBase}/runs/318/jobs/test-1.22#L6`}>View log lines 41–44</Link></div></div>
  );
  return (
    <>
      <div className="row" style={{ marginBottom: 10 }}>
        <span className="hint">3 files changed, +31 −3</span><span style={{ flex: 1 }} />
        <div className="tier" role="radiogroup" aria-label="Diff layout"><button role="radio" aria-checked={!split} className={split ? "" : "on"} onClick={() => setSplit(false)}>Unified</button><button role="radio" aria-checked={split} className={split ? "on" : ""} onClick={() => { setSplit(true); toast("Split view arrives with the diff engine in M5"); }}>Split</button></div>
        <Button sm onClick={() => toast("Review submitted: Comment")}>Review changes</Button>
      </div>
      <div ref={(e) => { refs.current[0] = e; }}><DiffView path="internal/retry/backoff.go" rows={DIFF1} adds={6} dels={1} owner="@northwind/backend" after={thread} viewed={!!viewed.a} onViewed={(v) => setViewed({ ...viewed, a: v })} /></div>
      <div ref={(e) => { refs.current[1] = e; }}><DiffView path="internal/retry/backoff_test.go" rows={DIFF2} adds={23} dels={1} after={annot} style={{ marginTop: 12 }} viewed={!!viewed.b} onViewed={(v) => setViewed({ ...viewed, b: v })} /></div>
    </>
  );
}
