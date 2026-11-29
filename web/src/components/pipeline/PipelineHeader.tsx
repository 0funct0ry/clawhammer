import { Link } from "../../router/Link";
import { Badge } from "../ui/Badge";
import { Select } from "../ui/Select";

/**
 * Header of a Pipeline page: display name, stem and file path, yaml/toml badge, error and warning counts, the ref switcher
 * (a custom Select over branches and tags) and the Edit Pipeline link into the web editor on that file and ref.
 */
export function PipelineHeader({ name, stem, path, format, errors, warnings, refName, refs, onRef, editTo }: {
  name: string; stem: string; path: string; format: string; errors: number; warnings: number; refName: string; refs: string[]; onRef: (r: string) => void; editTo: string;
}) {
  const list = refs.includes(refName) ? refs : [refName, ...refs];
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2">
      <h2 className="h1 m-0">{name}</h2>
      <code className="text-xs text-muted-foreground">{stem}</code>
      <Badge variant="secondary">{format}</Badge>
      {errors > 0 && <Badge variant="destructive">{errors} {errors === 1 ? "error" : "errors"}</Badge>}
      {warnings > 0 && <Badge variant="warning">{warnings} {warnings === 1 ? "warning" : "warnings"}</Badge>}
      <span className="font-mono text-xs text-muted-foreground">{path}</span>
      <span className="flex-1" />
      <Select label="Ref" value={refName} onChange={onRef} options={list.map((r) => ({ value: r, label: `ref: ${r}` }))} />
      <Link to={editTo} className="btn sm">Edit Pipeline</Link>
    </div>
  );
}
