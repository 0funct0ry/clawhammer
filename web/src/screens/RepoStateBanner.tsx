import type { Repo } from "../lib/repos";
import { Link } from "../router/Link";

/**
 * Banner above a Repository that is still being imported (`migration_state` "running" or "failed", visible only to the
 * requester and site admins) or that is a pull Mirror (read-only). Renders nothing for an ordinary Repository.
 */
export function RepoStateBanner({ repo, migrationId }: { repo: Pick<Repo, "is_mirror"> & { migration_state?: string }; migrationId?: string }) {
  const st = repo.migration_state;
  if (st && st !== "none") {
    return (
      <div role="status" className="row" style={{ padding: "8px 14px", background: "var(--secondary)", justifyContent: "space-between" }}>
        <span>{st === "failed" ? "The import of this Repository failed." : "This Repository is being imported and is only visible to you."}</span>
        {migrationId && <Link to={`/migrations/${migrationId}`}>View migration</Link>}
      </div>
    );
  }
  if (repo.is_mirror) {
    return <div role="status" style={{ padding: "8px 14px", background: "var(--secondary)" }}>This is a pull Mirror: it is read-only and follows its source. Convert it in Settings › Mirrors to make it a regular Repository.</div>;
  }
  return null;
}
