import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";

/**
 * Checks tab of a Pull Request (mockup "Checks"): the Job list of the head commit's Run on the left and the selected Job's log on the right.
 * Runs arrive with Pipelines (M13); until then both panes show a real empty state, and M13 fills the layout in.
 */
export function PullChecks() {
  return (
    <div className="grid items-start gap-4 md:grid-cols-[260px_1fr]">
      <Card aria-label="Jobs" className="overflow-hidden">
        <div className="border-b border-border bg-secondary px-3 py-2 text-xs font-semibold">Jobs</div>
        <EmptyState icon="play" title="No checks yet" description="Jobs of Runs triggered by the head commit will be listed here." />
      </Card>
      <Card aria-label="Job log" className="overflow-hidden">
        <EmptyState icon="terminal" title="No checks have run on this Pull Request yet" description="Select a Job to read its log. Runs triggered by the head commit will appear here once Pipelines execute." />
      </Card>
    </div>
  );
}
