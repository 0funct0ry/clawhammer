import { Box } from "../components/Box";
import { CodeView } from "../components/CodeView";
import { useApiGet } from "../lib/useApiGet";

/** Admin › Configuration: the effective configuration (file, environment and flags merged) as read-only JSON in a CodeView. Secrets are shown as ***. Change it in the config file or environment and restart. */
export function AdminConfig() {
  const r = useApiGet<{ config: unknown }>("/admin/config");
  return <Box title="Effective configuration">{r.data && <CodeView code={JSON.stringify(r.data.config, null, 2)} lang="text" />}</Box>;
}
