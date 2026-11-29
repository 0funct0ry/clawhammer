import type { GraphNode, JobPlan } from "../../lib/pipelines";
import { Button } from "../Button";

/**
 * Side panel for the selected Job: image, `when`, Step count, Services, environment variable names, `needs`, and (after a
 * simulation) the planned instances with their state and skip reason.
 */
export function JobDetailPanel({ node, instances, onClose }: { node: GraphNode; instances?: JobPlan[]; onClose: () => void }) {
  const row = (k: string, v: React.ReactNode) => <div className="flex gap-2 py-1"><dt className="w-20 flex-none text-muted-foreground">{k}</dt><dd className="m-0 min-w-0 break-words">{v}</dd></div>;
  return (
    <aside aria-label={`Job ${node.name}`} className="w-72 flex-none rounded-lg border border-border bg-card p-3 text-[13px]">
      <div className="mb-2 flex items-center gap-2"><h3 className="m-0 flex-1 text-sm font-semibold">{node.name}</h3><Button sm onClick={onClose} aria-label="Close">Close</Button></div>
      <dl className="m-0">
        {node.image && row("Image", <code>{node.image}</code>)}
        {row("Steps", node.steps)}
        {node.matrix_size > 1 && row("Matrix", `${node.matrix_size} instances`)}
        {node.needs.length > 0 && row("Needs", node.needs.join(", "))}
        {node.when && row("When", <code>{node.when}</code>)}
        {node.services && node.services.length > 0 && row("Services", node.services.join(", "))}
        {node.env_keys && node.env_keys.length > 0 && row("Env", node.env_keys.join(", "))}
      </dl>
      {instances && instances.length > 0 && (
        <ul className="m-0 mt-2 list-none border-t border-border-subtle p-0 pt-2">
          {instances.map((j) => (
            <li key={j.id} className="py-0.5"><span className="font-mono text-xs">{j.id}</span> <strong>{j.state}</strong>{j.conditional && " (conditional)"}{j.reason && <span className="block text-xs text-muted-foreground">{j.reason}</span>}</li>
          ))}
        </ul>
      )}
    </aside>
  );
}
