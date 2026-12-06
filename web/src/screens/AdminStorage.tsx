import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useApiGet } from "../lib/useApiGet";
import { fmtBytes } from "./AdminDashboard";
import { AdminStorageRepos } from "./AdminStorageRepos";

type Storage = { repos: number; repo_bytes: number; orphans: number; artifacts?: { count: number; bytes: number; expired_count: number; expired_bytes: number } };

/**
 * Admin › Storage: Repository disk use, orphaned directories (cleared by the storage.sweep operation on the Dashboard), Artifact usage
 * with a "Purge expired" button (starts the artifacts.purge task, see Tasks and queues) and the ten largest Repositories.
 */
export function AdminStorage() {
  const r = useApiGet<Storage>("/admin/storage");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const d = r.data;
  const purge = async () => {
    setErr(""); setNote("");
    try { await api("POST", "/admin/storage/purge"); setNote("Purge started. Follow it under Tasks and queues."); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <>
      <Box title="Storage">
        {d && <div className="flex flex-col gap-2 p-3 text-[13px]">
          <div className="flex justify-between"><span>Repositories</span><span>{d.repos}</span></div>
          <div className="flex justify-between"><span>Repository data on disk</span><span>{fmtBytes(d.repo_bytes)}</span></div>
          <div className="flex justify-between"><span>Orphaned directories</span><span>{d.orphans}</span></div>
        </div>}
      </Box>
      {d?.artifacts && (
        <Box title="Artifacts">
          <div className="flex flex-col gap-2 p-3 text-[13px]">
            <div className="flex justify-between"><span>Artifacts stored</span><span>{d.artifacts.count} · {fmtBytes(d.artifacts.bytes)}</span></div>
            <div className="flex justify-between"><span>Expired, not yet purged</span><span>{d.artifacts.expired_count} · {fmtBytes(d.artifacts.expired_bytes)}</span></div>
            <FormError message={err} />
            {note && <p role="status">{note}</p>}
            <div><Button onClick={purge}>Purge expired</Button></div>
          </div>
        </Box>
      )}
      <Box title="Repository sizes"><AdminStorageRepos /></Box>
    </>
  );
}
