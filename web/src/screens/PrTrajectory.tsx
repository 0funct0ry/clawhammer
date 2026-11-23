import { EmptyState } from "../components/EmptyState";

/** Pull Request › Trajectory* tab. Trajectories arrive with Agents (M23); until then an empty state. */
export function PrTrajectory() {
  return <EmptyState title="No Trajectory" hint="This Pull Request has no Trajectory attached. Agents attach one when they open or update a Pull Request." />;
}
