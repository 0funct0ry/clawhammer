import { Box } from "../components/Box";
import { Chip } from "../components/Chip";

/** Admin Runners table (mockup): embedded and standalone Runners with status and current Job. */
export function AdminRunners() {
  return (
    <Box title="Runners" style={{ marginTop: 16 }}><table className="t">
      <thead><tr><th>Name</th><th>Kind</th><th>Labels</th><th>Status</th><th>Current Job</th></tr></thead>
      <tbody>
        <tr><td>embedded</td><td>embedded, docker</td><td><code>linux embedded</code></td><td><Chip tone="straw">busy 1/1</Chip></td><td>atlas-api ci #318 test (go 1.23)</td></tr>
        <tr><td>mac-mini-01</td><td>standalone, shell</td><td><code>macos arm64 xcode</code></td><td><Chip tone="ok">idle</Chip></td><td className="hint">none</td></tr>
        <tr><td>build-box</td><td>standalone, podman</td><td><code>linux amd64 large</code></td><td><Chip>offline 2 h</Chip></td><td className="hint">none</td></tr>
      </tbody>
    </table></Box>
  );
}
