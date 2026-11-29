import { Alert } from "../ui/Alert";

/** Warning shown on the Runs pages while the embedded Runner cannot reach a container runtime; Jobs stay queued until it can. Renders nothing without a notice. */
export function RunnerBanner({ notice }: { notice?: string }) {
  if (!notice) return null;
  return <Alert variant="warning" title="Runs cannot start">{notice}. Jobs stay queued until a container runtime (Docker or Podman) is reachable.</Alert>;
}
