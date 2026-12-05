import { useEffect, useState } from "react";
import { useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { Who } from "./Who";

/**
 * "Authored with @scout (claude-code)" line in a Pull Request header when its author is an Agent.
 * `slug` is the Agent; the client comes from GET /principals/{slug} and is left out until it loads
 * or if the lookup fails. Renders nothing while agent features are off.
 */
export function AuthoredWith({ slug }: { slug: string }) {
  const [agents] = useShowAgents();
  const [client, setClient] = useState("");
  useEffect(() => {
    if (!agents) return;
    let live = true;
    api<{ client?: string }>("GET", `/principals/${encodeURIComponent(slug)}`).then((c) => live && setClient(c.client ?? ""), () => undefined);
    return () => { live = false; };
  }, [agents, slug]);
  if (!agents) return null;
  return <span className="hint">Authored with <Who k={slug} agent />{client && ` (${client})`}</span>;
}
