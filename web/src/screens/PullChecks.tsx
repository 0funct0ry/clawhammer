import { Box } from "../components/Box";

/** Checks tab of a Pull Request. Runs on the head commit appear here once Pipelines execute (M13); until then it explains that. */
export function PullChecks() {
  return <Box><div className="empty">No checks have run on this Pull Request yet. Runs triggered by its head commit will appear here.</div></Box>;
}
