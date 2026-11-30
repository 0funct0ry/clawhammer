import { Badge } from "../ui/Badge";
import { isNew } from "../../lib/failures";

/** `new` (amber) when the finding first appeared in this Run, else `seen before #n` (the Run where it first appeared). */
export function FailureBadge({ firstSeenRun, runNumber }: { firstSeenRun?: number; runNumber: number }) {
  if (isNew({ first_seen_run: firstSeenRun }, runNumber)) return <Badge variant="warning">new</Badge>;
  return <Badge variant="secondary">seen before #{firstSeenRun}</Badge>;
}
