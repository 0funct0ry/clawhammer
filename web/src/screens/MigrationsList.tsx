import { useEffect, useState } from "react";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { PageContainer } from "../components/layout/PageContainer";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Migration } from "../lib/migrations";
import { Link } from "../router/Link";

/** `/migrations`: the signed-in User's recent migrations (all of them for a site admin with `?all=true`), newest first. */
export function MigrationsList() {
  const [items, setItems] = useState<Migration[] | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => { api<{ items: Migration[] }>("GET", "/migrations").then((r) => setItems(r.items), (e) => setErr(errorText(e))); }, []);
  return (
    <PageContainer size="default">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Migrations</h1>
      <FormError message={err} />
      {items && items.length === 0 && <EmptyState title="No migrations yet" hint="Import a Repository from GitHub, Gitea, Forgejo or a Git URL." action={<Link to="/new/migrate">Start a migration</Link>} />}
      {items?.map((m) => (
        <div key={m.id} className="row" style={{ padding: "8px 0", borderTop: "1px solid var(--border)", justifyContent: "space-between" }}>
          <Link to={`/migrations/${m.id}`}>{m.source_owner}/{m.source_name}</Link>
          <span><Chip tone={m.status === "completed" ? "ok" : m.status === "failed" ? "err" : "ghost"}>{m.status}</Chip> <span className="hint">{new Date(m.created_at).toLocaleString()}</span></span>
        </div>
      ))}
    </PageContainer>
  );
}
