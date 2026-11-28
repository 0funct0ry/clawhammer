import { useCallback, useEffect, useState } from "react";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { Box } from "./Box";
import { Button } from "./Button";
import { EmptyState } from "./EmptyState";
import { FormError } from "./FormError";
import { Table } from "./Table";
import { toast } from "./toastBus";

type Row = { id: string; owner: string; name: string; visibility: string };

/** Admin › Repositories › Deleted: soft-deleted Repositories (kept 7 days, name reserved) with a Restore button each (POST /admin/repos/{id}/restore). */
export function AdminDeletedRepos() {
  const [rows, setRows] = useState<Row[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ repos: Row[] }>("GET", "/admin/repos-deleted").then((d) => setRows(d.repos), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  return (
    <Box title="Deleted Repositories" right={rows?.length}>
      <div className="px-3"><FormError message={err} /></div>
      {rows && rows.length === 0 ? <EmptyState title="Nothing deleted" hint="Deleted Repositories stay here for 7 days and can be restored." /> : rows && (
        <Table rows={rows} columns={[
          { key: "r", header: "Repository", render: (r) => `${r.owner}/${r.name}` },
          { key: "d", header: "", render: (r) => <Button sm aria-label={`Restore ${r.owner}/${r.name}`} onClick={() => api("POST", `/admin/repos/${r.id}/restore`).then(() => { toast("Repository restored"); return load(); }, (e) => setErr(errorText(e)))}>Restore</Button> },
        ]} />)}
    </Box>
  );
}
