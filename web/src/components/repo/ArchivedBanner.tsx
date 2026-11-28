import { Alert } from "../ui/Alert";

/** Banner shown on every Repository page while it is archived: read-only, with the archive date when known. Renders nothing otherwise. */
export function ArchivedBanner({ archived, at }: { archived?: boolean; at?: string }) {
  if (!archived) return null;
  return <div className="mb-3"><Alert variant="warning" title="This Repository is archived">It is read-only{at ? `, since ${new Date(at).toLocaleDateString()}` : ""}: no pushes, Issues, Pull Requests or edits. An administrator can unarchive it in settings.</Alert></div>;
}
