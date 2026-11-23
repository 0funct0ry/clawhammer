import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { toast } from "../components/toastBus";
import { Icon } from "../icons/Icon";

const FILES: [change: "modify" | "add" | "delete", path: string, reason: string][] = [
  ["modify", "internal/retry/backoff.go", "fix loop bound, document MaxAttempts=0"],
  ["modify", "internal/retry/backoff_test.go", "table cases for 0, 1, 3, 5 attempts"],
  ["add", "internal/retry/example_test.go", "runnable example for docs"],
];

/** Plan r2 card from the mockup: violet header with approval chip, approach, file list with change kinds, Tests/Risks key-values and the scope footer. */
export function PlanCard() {
  return (
    <div className="plan" aria-label="Plan">
      <div className="hd"><Icon name="plan" />Plan r2 by scout<Chip tone="ok" style={{ marginLeft: "auto" }}>Approved by Daniel Brooks</Chip></div>
      <div className="bd">
        <p style={{ margin: "0 0 8px", fontWeight: 600 }}>Make retry backoff respect max_attempts</p>
        <p style={{ margin: "0 0 10px", color: "var(--muted-foreground)" }}>Loop runs <code>attempt := 1; attempt &lt; MaxAttempts</code>. Switch to counting from 0 with <code>&lt;=</code> semantics explained in a doc comment; treat 0 as “one attempt, no retry”. Write the table test first so it fails on main.</p>
        <div className="files">{FILES.map(([c, p, r]) => <div key={p}><span className={`chg ${c}`}>{c}</span><code>{p}</code><span className="hint">{r}</span></div>)}</div>
        <dl className="kv" style={{ marginTop: 10 }}>
          <dt>Tests</dt><dd><code>go test ./internal/retry/...</code></dd>
          <dt>Risks</dt><dd>Callers relying on the missing attempt see one more call</dd>
          <dt>Out of scope</dt><dd>Jitter</dd>
          <dt>Estimated</dt><dd>~40 changed lines</dd>
        </dl>
      </div>
      <div className="act"><span className="hint">Pushes outside these 3 files (plus test files) are refused with <code>plan.scope</code>.</span><span style={{ flex: 1 }} /><Button sm onClick={() => toast("r1 → r2: +1 file, zero-attempt case added")}>Compare with r1</Button></div>
    </div>
  );
}
