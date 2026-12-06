import { CommitStatusIcon } from "../pipeline/CommitStatusIcon";
import { Icon } from "../../icons/Icon";
import { ago, short, type RefDoc } from "../../lib/browse";
import { isActive, type Lease } from "../../lib/leases";
import { Link } from "../../router/Link";
import { LeaseChip } from "../LeaseChip";
import { Badge } from "../ui/Badge";
import { DropdownMenu } from "../ui/DropdownMenu";
import { Table } from "../ui/Table";

function Bars({ behind, ahead }: { behind: number; ahead: number }) {
  const max = Math.max(1, behind, ahead);
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground" aria-label={`${behind} behind, ${ahead} ahead`}>
      <span>{behind}</span><span aria-hidden className="flex h-1.5 w-20 items-center gap-px"><span className="flex h-full flex-1 justify-end"><span className="h-full rounded-l bg-destructive/60" style={{ width: `${(behind / max) * 100}%` }} /></span><span className="flex h-full flex-1"><span className="h-full rounded-r bg-success" style={{ width: `${(ahead / max) * 100}%` }} /></span></span><span>{ahead}</span>
    </span>
  );
}

/**
 * Branch table (mockup Branches): name with default/protected badges, last commit and who/when, behind/ahead bars
 * against the default branch, a "New Pull Request" link into Compare and a row menu (Rename, Delete). The default branch
 * and read-only viewers get no menu. `canWrite` hides the menu for readers. `leases` (the Repository's Leases) adds a live "leased by @x" chip beside leased branches.
 */
export function BranchTable({ base, def, rows, canWrite, onRename, onDelete, leases = [] }: { base: string; def: string; rows: RefDoc[]; canWrite: boolean; onRename: (name: string) => void; onDelete: (name: string) => void; leases?: Lease[] }) {
  return (
    <Table caption="Branches" rows={rows} rowKey={(r) => r.name} empty="No branches match."
      columns={[
        { key: "n", header: "Branch", render: (r) => <span className="flex flex-wrap items-center gap-1.5"><Icon name="branch" size={14} /><Link to={`${base}/tree/${r.name}`} className="font-mono">{r.name}</Link>{r.default && <Badge variant="default">default</Badge>}{r.protected && <Badge variant="warning">protected</Badge>}{leases.filter((l) => l.target_kind === "branch" && l.target === r.name && isActive(l, Date.now())).map((l) => <LeaseChip key={l.id} lease={l} />)}</span> },
        { key: "u", header: "Updated", render: (r) => r.commit ? <span className="text-muted-foreground">{r.commit.author} · {ago(r.commit.when)} · <Link to={`${base}/commit/${r.sha}`} className="font-mono">{short(r.sha)}</Link> <CommitStatusIcon state={r.status} to={`${base}/commit/${r.sha}`} /></span> : "" },
        { key: "b", header: `Behind | Ahead of ${def}`, render: (r) => r.default ? "" : <Bars behind={r.behind} ahead={r.ahead} /> },
        { key: "p", header: "", render: (r) => r.default ? "" : <Link to={`${base}/compare/${def}...${r.name}`} className="text-[13px]">{r.ahead > 0 ? "New Pull Request" : "Compare"}</Link> },
        { key: "m", header: <span className="sr-only">Actions</span>, className: "w-10 text-right", render: (r) => !canWrite || r.default ? "" : (
          <DropdownMenu label={`Actions for ${r.name}`} align="end" triggerClassName="size-7 justify-center rounded-md hover:bg-accent" trigger={<span aria-hidden>⋯</span>}
            items={[{ label: "Rename", onSelect: () => onRename(r.name) }, { label: "Delete", destructive: true, onSelect: () => onDelete(r.name) }]} />
        ) },
      ]} />
  );
}
