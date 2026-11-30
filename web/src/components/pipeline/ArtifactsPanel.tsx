import { Badge } from "../ui/Badge";
import { formatBytes, type ArtifactJson } from "../../lib/artifacts";

/**
 * The Artifacts tab of the Run page: name, Job, size, file count, expiry and a Download link
 * (`/api/v1/artifacts/{id}/download`, which needs sign-in). Expired Artifacts show an "Expired" badge and no link.
 * There is no in-browser file browsing; the CLI extracts them (`run artifacts download`).
 */
export function ArtifactsPanel({ artifacts }: { artifacts: ArtifactJson[] }) {
  if (artifacts.length === 0) return <p className="m-0 p-3 text-[13px]">This Run produced no Artifacts. Add an <code>artifacts</code> block to a Job to keep files.</p>;
  return (
    <table className="w-full text-[13px]">
      <thead><tr className="text-left text-xs text-muted-foreground"><th className="p-2">Name</th><th className="p-2">Job</th><th className="p-2">Size</th><th className="p-2">Files</th><th className="p-2">Expires</th><th className="p-2" /></tr></thead>
      <tbody>{artifacts.map((a) => (
        <tr key={a.id} className="border-t border-border">
          <td className="p-2"><code>{a.name}</code></td>
          <td className="p-2">{a.job_key}</td>
          <td className="p-2">{a.status === "expired" ? "–" : formatBytes(a.size)}</td>
          <td className="p-2">{a.file_count}</td>
          <td className="p-2">{a.status === "expired" ? <Badge variant="secondary">Expired</Badge> : a.expires_at ? new Date(a.expires_at).toLocaleDateString() : "never"}</td>
          <td className="p-2 text-right">{a.status === "available" && <a href={`/api/v1/artifacts/${a.id}/download`} download aria-label={`Download ${a.name}`}>Download</a>}</td>
        </tr>
      ))}</tbody>
    </table>
  );
}
