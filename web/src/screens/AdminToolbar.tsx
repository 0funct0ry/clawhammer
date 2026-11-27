import { Input } from "../components/ui/Input";
import { Pagination } from "../components/ui/Pagination";
import { Select } from "../components/ui/Select";

/** Search box and sort menu above an admin table. Props: `q`/`onQ`, `sort`/`onSort` with `sorts` (value and label options) and an accessible `label` for the search. */
export function AdminToolbar({ q, onQ, sort, onSort, sorts, label }: { q: string; onQ: (v: string) => void; sort: string; onSort: (v: string) => void; sorts: { value: string; label: string }[]; label: string }) {
  return (
    <div className="flex flex-wrap items-center gap-2 p-3">
      <Input aria-label={label} placeholder={`${label}…`} value={q} onChange={(e) => onQ(e.target.value)} className="max-w-64" />
      <Select label="Sort" value={sort} onChange={onSort} options={sorts} />
    </div>
  );
}

/** Pager shown under an admin table; hidden when there is a single page. */
export function AdminPager({ page, pageCount, onChange }: { page: number; pageCount: number; onChange: (p: number) => void }) {
  return pageCount > 1 ? <Pagination page={page} pageCount={pageCount} onChange={onChange} /> : null;
}
