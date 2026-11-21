import { Box } from "../components/Box";
import { StatusIcon } from "../components/StatusIcon";
import { runStore } from "../lib/runStream";
import { Link } from "../router/Link";
import { repoBase, type Status } from "../mock/data";

/** PR Checks tab (mockup): Jobs of ci #318 with status and duration; rows open the Job log. */
export function PrChecks() {
  const run = runStore.use();
  const rows: [Status, string, string, string][] = [
    ["ok", "ci / lint", "38s", "lint"], ["err", "ci / test (go 1.22)", "1m 04s", "test-1.22"],
    [run.done ? "ok" : "run", "ci / test (go 1.23)", run.done ? "2m 07s" : "1m 52s", "test-1.23"],
    [run.done ? "skip" : "q", "ci / build", run.done ? "skipped" : "waiting on test", "build"],
  ];
  return (
    <Box title="ci #318" right="pull_request, started 2m 41s ago"><div className="list">
      {rows.map(([s, n, d, k]) => <Link key={n} to={`${repoBase}/runs/318/jobs/${k}`} data-row=""><StatusIcon s={s} /><span className="t">{n}</span><span className="end">{d}</span></Link>)}
    </div></Box>
  );
}
