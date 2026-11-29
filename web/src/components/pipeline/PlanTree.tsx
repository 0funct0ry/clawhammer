import type { Plan } from "../../lib/pipelines";
import { StatusIcon } from "../StatusIcon";

/** The planned Job tree of a simulation: one row per Job instance with its state, `needs`, skip reason and deferred fields; or why the event did not match. */
export function PlanTree({ plan }: { plan: Plan }) {
  if (!plan.matched) return <p role="status" className="sub">This event does not trigger the Pipeline: {plan.reason}.</p>;
  return (
    <div>
      {plan.concurrency_group && <p className="sub">Concurrency group: <code>{plan.concurrency_group}</code></p>}
      <ul className="m-0 list-none p-0" aria-label="Planned Jobs">
        {plan.jobs.map((j) => (
          <li key={j.id} className="flex items-start gap-2 border-t border-border-subtle py-1.5 text-[13px] first:border-0">
            <StatusIcon s={j.state === "skipped" ? "skip" : j.state === "blocked" ? "q" : "run"} />
            <div className="min-w-0">
              <span className="font-semibold">{j.name}</span> <span className="text-muted-foreground">{j.state}</span>
              {j.conditional && <span className="text-warning"> · runs if <code>{j.when}</code></span>}
              {j.needs && j.needs.length > 0 && j.state !== "skipped" && <span className="block text-xs text-muted-foreground">needs {j.needs.join(", ")}</span>}
              {j.reason && <span className="block text-xs text-muted-foreground">{j.reason}</span>}
              {j.deferred && j.deferred.length > 0 && <span className="block text-xs text-muted-foreground">deferred until run time: {j.deferred.join(", ")}</span>}
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}
