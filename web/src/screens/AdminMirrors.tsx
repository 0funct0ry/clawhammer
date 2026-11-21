import { Box } from "../components/Box";
import { StatusIcon } from "../components/StatusIcon";

/** Admin Mirrors list (mockup): sync state and the last error. */
export function AdminMirrors() {
  return (
    <Box title="Mirrors" style={{ marginTop: 16 }}><div className="list">
      <div><StatusIcon s="ok" /><span><b>harbor-cli</b> push to github.com/northwind/harbor-cli</span><span className="end">synced 12 min ago</span></div>
      <div><StatusIcon s="err" /><span><b>infra</b> pull from gitea.internal/ops/infra</span><span className="end" style={{ color: "var(--err)" }}>auth failed: token expired</span></div>
    </div></Box>
  );
}
