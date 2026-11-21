import { useEffect, useRef, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { CodeView } from "../components/CodeView";
import { LogView } from "../components/LogView";
import { StatusIcon } from "../components/StatusIcon";
import { Tabs } from "../components/Tabs";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useKey } from "../lib/useKey";
import { runStore } from "../lib/runStream";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";
import { FAILURE_BUNDLE, LOG22, LOG23, LOGLINT, PIPELINE_TOML, PIPELINE_YAML, type Status } from "../mock/data";

const NAMES: Record<string, string> = { "test-1.23": "test (go 1.23)", "test-1.22": "test (go 1.22)", lint: "lint", build: "build" };

/**
 * Run page (mockup `V.run`, ci #318): Job graph (click a Job to see its log),
 * Logs with simulated SSE tail and follow, Failures with the failure bundle,
 * and Pipeline source as YAML or TOML. `job` comes from `/runs/318/jobs/<key>`.
 */
export function RunDetail({ owner, repo, job = "test-1.23" }: { owner: string; repo: string; job?: string }) {
  const navigate = useNavigate();
  const s = runStore.use();
  const [tab, setTab] = useState("logs");
  const [fmt, setFmt] = useState<"yaml" | "toml">("yaml");
  const log = useRef<HTMLDivElement>(null);
  const sel = NAMES[job] ? job : "test-1.23";
  const b = `/${owner}/${repo}`;
  const lines = sel === "test-1.23" ? LOG23.slice(0, s.lines) : sel === "test-1.22" ? LOG22 : sel === "lint" ? LOGLINT : [];
  useEffect(() => { if (log.current && sel === "test-1.23") log.current.scrollTop = log.current.scrollHeight; }, [s.lines, sel]);
  const fails = lines.map((l, i) => (l[0] === "e" ? i + 1 : 0)).filter(Boolean);
  const jumpFail = (d: 1 | -1) => {
    const cur = Number(window.location.hash.replace("#L", "")) || 0;
    const t = d === 1 ? fails.find((x) => x > cur) : [...fails].reverse().find((x) => x < cur);
    if (t) { window.location.hash = `L${t}`; document.getElementById(`L${t}`)?.scrollIntoView?.({ block: "center" }); }
  };
  useKey("n", () => jumpFail(1));
  useKey("p", () => jumpFail(-1));
  const node = (id: string, st: Status, t: string) => (
    <div className={`job${sel === id ? " on" : ""}`} role="button" tabIndex={0} onClick={() => { setTab("logs"); navigate(`${b}/runs/318/jobs/${id}`); }}>
      <StatusIcon s={st} /><span>{NAMES[id]}</span><span className="tm">{t}</span>
    </div>
  );
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      <h1 className="h1"><StatusIcon s={s.done ? "err" : "run"} /> ci <span className="num">#318</span></h1>
      <p className="sub">pull_request on <Link to={`${b}/pulls/57`}>#57</Link> from <code>agent/scout/42-retry-backoff</code> at <code>c41d9a0</code>, triggered by <Who k="scout" />. Embedded Runner, Docker.</p>
      <div className="row" style={{ margin: "12px 0" }}>
        <Button onClick={() => toast("Re-running failed Jobs")}>Re-run failed Jobs</Button><Button onClick={() => toast("Run cancelled")}>Cancel</Button>
        <span style={{ flex: 1 }} /><span className="hint">Pipeline <code>.clawhammer/pipeline.yaml</code></span>
      </div>
      <Box><div className="graph">
        <div className="gcol">{node("lint", "ok", "38s")}</div><span className="arrow">→</span>
        <div className="gcol">{node("test-1.22", "err", "1m 04s")}{node("test-1.23", s.done ? "ok" : "run", s.done ? "2m 07s" : "running")}</div><span className="arrow">→</span>
        <div className="gcol">{node("build", s.done ? "skip" : "q", s.done ? "skipped" : "blocked")}</div>
      </div></Box>
      <div style={{ marginTop: 14 }}>
        <Tabs variant="tabs" active={tab} onSelect={setTab} items={[
          { id: "logs", label: `Logs: ${NAMES[sel]}` }, { id: "failures", label: <>Failures <Chip tone="err">1</Chip></> }, { id: "source", label: "Pipeline source" },
        ]} extra={<span className="hint" style={{ padding: 7 }}>f follow, n / p next failure</span>} />
        {tab === "logs" && (sel === "build"
          ? <div className="log"><div className="ln"><span className="no" /><span className="tx dim">{s.done ? "Job skipped: needs test" : "Waiting on test (go 1.22), test (go 1.23)"}</span></div></div>
          : <LogView ref={log} lines={lines} streaming={sel === "test-1.23" && !s.done} />)}
        {tab === "failures" && (
          <div className="box" style={{ borderRadius: "0 0 8px 8px", borderTop: 0 }}>
            <div className="list"><div><StatusIcon s="err" /><div><div className="t"><code>internal/retry/backoff_test.go:11</code> undefined: slices.Repeat</div><div className="m">go-test, Job test (go 1.22), step “unit tests”, fingerprint go-build:retry:slices.Repeat</div></div><span className="end"><Chip tone="err">new</Chip><Link to={`${b}/pulls/57/files`}>in diff</Link></span></div></div>
            <div style={{ padding: "10px 12px", borderTop: "1px solid var(--line2)" }}>
              <div className="row"><b>Failure bundle</b><span className="hint">clawhammer.failures/v1, same JSON agents get from run_failures</span><span style={{ flex: 1 }} /><Button sm onClick={() => { navigator.clipboard?.writeText(JSON.stringify(FAILURE_BUNDLE, null, 2)).catch(() => {}); toast("Copied failures.json"); }}>Copy JSON</Button><Button sm onClick={() => toast("SARIF 2.1.0 export arrives in M15")}>SARIF</Button></div>
              <pre className="mono" style={{ background: "var(--panel2)", padding: 10, borderRadius: 6, overflow: "auto", margin: "8px 0 0" }}>{JSON.stringify(FAILURE_BUNDLE, null, 2)}</pre>
            </div>
          </div>
        )}
        {tab === "source" && (
          <div className="box" style={{ borderRadius: "0 0 8px 8px", borderTop: 0 }}>
            <Tabs variant="tabs" style={{ borderRadius: 0 }} active={fmt} onSelect={(f) => setFmt(f as "yaml" | "toml")} items={[{ id: "yaml", label: "YAML" }, { id: "toml", label: "TOML" }]}
              extra={<span className="hint" style={{ padding: 7 }}>Authored as <code>.clawhammer/pipeline.yaml</code>; TOML view converted with <code>clawhammer pipeline convert</code></span>} />
            {fmt === "toml" ? <CodeView code={PIPELINE_TOML} lang="toml" /> : <CodeView code={PIPELINE_YAML} lang="yaml" />}
          </div>
        )}
      </div>
    </div>
  );
}
