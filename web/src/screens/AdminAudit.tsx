import { useState } from "react";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { Table } from "../components/Table";
import { Input } from "../components/Input";
import { Select } from "../components/ui/Select";
import { useShowAgents } from "../lib/agentFeatures";
import { useApiGet } from "../lib/useApiGet";

type Entry = { id: string; actor: string; on_behalf_of?: string; action: string; subject: string; decision: string; rule: string; ip: string; at: string };
const PER = 50;

/** Audit log: events newest first, fifty per page, with filters for actor, action prefix and decision (plus Sponsor and rule when agent features are on). On the site log, the Export links download the whole filtered log as NDJSON or CSV. `path` is the list endpoint: `/admin/audit` (site administration, the default) or `/orgs/{org}/audit-log` (Organization owners). A full page means there may be more, so Next stays enabled. */
export function AdminAudit({ path = "/admin/audit" }: { path?: string }) {
  const [page, setPage] = useState(1);
  const [agents] = useShowAgents();
  const [f, setF] = useState({ actor: "", action: "", decision: "", sponsor: "", rule: "" });
  const set = (k: keyof typeof f, v: string) => { setF((x) => ({ ...x, [k]: v })); setPage(1); };
  const qs = new URLSearchParams({ page: String(page), per: String(PER) });
  for (const [k, v] of Object.entries(f)) if (v.trim()) qs.set(k, v.trim());
  const r = useApiGet<{ entries: Entry[] }>(`${path}?${qs}`);
  const rows = r.data?.entries ?? [];
  const filtered = Object.values(f).some((v) => v.trim());
  const exportQs = new URLSearchParams(qs); exportQs.delete("page"); exportQs.delete("per");
  return (
    <Box title="Audit log" right={path === "/admin/audit" ? <span className="flex gap-3 text-xs"><a href={`/api/v1/admin/audit/export?${exportQs}`}>Export NDJSON</a><a href={`/api/v1/admin/audit/export?${new URLSearchParams([...exportQs, ["format", "csv"]])}`}>Export CSV</a></span> : undefined}>
      <div className="row" style={{ padding: "10px 14px", gap: 8, flexWrap: "wrap" }}>
        <Input aria-label="Filter by actor" placeholder="actor" value={f.actor} onChange={(e) => set("actor", e.target.value)} />
        <Input aria-label="Filter by action" placeholder="action prefix" value={f.action} onChange={(e) => set("action", e.target.value)} />
        <Select label="Decision" placeholder="any decision" options={[{ value: "", label: "any decision" }, { value: "allow", label: "allow" }, { value: "deny", label: "deny" }]} value={f.decision} onChange={(v) => set("decision", v)} />
        {agents && <Input aria-label="Filter by Sponsor" placeholder="sponsor" value={f.sponsor} onChange={(e) => set("sponsor", e.target.value)} />}
        {agents && <Input aria-label="Filter by rule" placeholder="rule" value={f.rule} onChange={(e) => set("rule", e.target.value)} />}
      </div>
      {r.data && rows.length === 0 && page === 1 ? <EmptyState title={filtered ? "No matching audit entries" : "No audit entries yet"} hint="Sign-ins, permission denials and administration actions are recorded here." /> : r.data && (
        <Table rows={rows} columns={[
          { key: "t", header: "When", render: (e) => new Date(e.at).toLocaleString() },
          { key: "a", header: "Actor", render: (e) => (e.actor || "—") + (e.on_behalf_of ? ` (for @${e.on_behalf_of})` : "") },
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
