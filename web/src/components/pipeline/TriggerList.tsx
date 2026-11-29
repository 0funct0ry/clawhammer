import type { PipelineModel } from "../../lib/pipelines";

/** Human-readable list of a Pipeline's triggers and their filters (the Triggers tab, above the simulator). Without `on` the Pipeline is manual-only. */
export function TriggerList({ model }: { model?: PipelineModel }) {
  const on = model?.on;
  const li = (name: string, detail: React.ReactNode) => <li key={name} className="py-1.5"><strong className="font-mono">{name}</strong>{detail && <span className="block text-muted-foreground">{detail}</span>}</li>;
  const list = (label: string, v?: string[]) => (v && v.length > 0 ? <span className="mr-3">{label}: <code>{v.join(", ")}</code></span> : null);
  if (!on) return <p className="sub">No <code>on</code> table: this Pipeline only runs when started manually.</p>;
  const items: React.ReactNode[] = [];
  if (on.push) items.push(li("push", on.push.branches?.length || on.push.tags?.length ? <>{list("branches", on.push.branches)}{list("tags", on.push.tags)}{list("paths", on.push.paths)}{list("paths_ignore", on.push.paths_ignore)}</> : "every branch and tag"));
  if (on.pull_request) items.push(li("pull_request", <>{list("base branches", on.pull_request.branches)}{list("paths", on.pull_request.paths)}<span>types: <code>{(on.pull_request.types?.length ? on.pull_request.types : ["opened", "synchronized", "reopened"]).join(", ")}</code></span></>));
  for (const [i, s] of (on.schedule ?? []).entries()) items.push(li(`schedule #${i + 1}`, <><code>{s.cron}</code> {s.timezone ?? "UTC"}{s.branch ? ` on ${s.branch}` : ""}</>));
  if (on.manual) items.push(li("manual", Object.keys(on.manual.inputs ?? {}).length ? <>inputs: {Object.entries(on.manual.inputs ?? {}).map(([k, v]) => `${k} (${v.type}${v.required ? ", required" : ""})`).join(", ")}</> : "no inputs"));
  if (on.webhook) items.push(li("webhook", on.webhook.secret ? <>secret: <code>{on.webhook.secret}</code></> : "unsigned"));
  if (on.agent) items.push(li("agent", on.agent.allowed === false ? "disabled" : "Agents may request Runs"));
  return <ul className="m-0 list-none divide-y divide-border-subtle p-0 text-[13px]" aria-label="Triggers">{items}</ul>;
}
