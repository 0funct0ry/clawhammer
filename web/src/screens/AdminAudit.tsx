import { useState } from "react";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { Table } from "../components/Table";
import { useApiGet } from "../lib/useApiGet";

type Entry = { id: string; actor: string; action: string; subject: string; decision: string; rule: string; ip: string; at: string };
const PER = 50;

/** Audit log: events newest first, fifty per page. `path` is the list endpoint: `/admin/audit` (site administration, the default) or `/orgs/{org}/audit-log` (Organization owners). A full page means there may be more, so Next stays enabled. */
export function AdminAudit({ path = "/admin/audit" }: { path?: string }) {
  const [page, setPage] = useState(1);
  const r = useApiGet<{ entries: Entry[] }>(`${path}?page=${page}&per=${PER}`);
  const rows = r.data?.entries ?? [];
  return (
    <Box title="Audit log">
      {r.data && rows.length === 0 && page === 1 ? <EmptyState title="No audit entries yet" hint="Sign-ins, permission denials and administration actions are recorded here." /> : r.data && (
        <Table rows={rows} columns={[
          { key: "t", header: "When", render: (e) => new Date(e.at).toLocaleString() },
          { key: "a", header: "Actor", render: (e) => e.actor || "—" },
          { key: "x", header: "Action", render: (e) => <code>{e.action}</code> },
          { key: "s", header: "Subject", render: (e) => e.subject },
          { key: "d", header: "Decision", render: (e) => <Chip tone={e.decision === "deny" ? "err" : "ok"}>{e.decision}</Chip> },
          { key: "i", header: "IP", render: (e) => e.ip },
        ]} />)}
      <div className="flex items-center justify-center gap-2 py-3 text-xs">
        <button type="button" className="btn" disabled={page <= 1} onClick={() => setPage(page - 1)}>Previous</button>
        <span>Page {page}</span>
        <button type="button" className="btn" disabled={rows.length < PER} onClick={() => setPage(page + 1)}>Next</button>
      </div>
    </Box>
  );
}
