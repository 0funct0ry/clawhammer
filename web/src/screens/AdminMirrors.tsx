import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { Table } from "../components/Table";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Mirror } from "../lib/migrations";
import { Link } from "../router/Link";

/** Admin › Mirrors: every Mirror on the server with its Repository, direction, status, last sync and last error. Failing Mirrors are listed first. */
export function AdminMirrors() {
  const [items, setItems] = useState<Mirror[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => { api<{ items: Mirror[] }>("GET", "/admin/mirrors").then((r) => setItems([...r.items].sort((a, b) => Number(b.status === "failed") - Number(a.status === "failed"))), (e) => setErr(errorText(e))); }, []);
  useEffect(load, [load]);
  return (
    <Box title="Mirrors">
      <FormError message={err} />
      {items && items.length === 0 && <EmptyState title="No Mirrors yet" hint="Push and pull Mirrors of every Repository are listed here." />}
      {items && items.length > 0 && <Table rows={items} columns={[
        { key: "r", header: "Repository", render: (m) => m.repo ? <Link to={`/${m.repo}/settings/mirrors`}>{m.repo}</Link> : m.repo_id },
        { key: "d", header: "Direction", render: (m) => m.direction },
        { key: "s", header: "Status", render: (m) => <Chip tone={m.status === "failed" ? "err" : m.enabled ? "ok" : "ghost"}>{m.enabled ? m.status : "disabled"}</Chip> },
        { key: "l", header: "Last sync", render: (m) => m.last_sync_at ? new Date(m.last_sync_at).toLocaleString() : "never" },
        { key: "e", header: "Last error", render: (m) => m.last_error ? <span title={m.last_error}>{m.last_error.slice(0, 60)}</span> : "" },
      ]} />}
    </Box>
  );
}
