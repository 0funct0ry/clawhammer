import { Input } from "../ui/Input";
import { Select } from "../ui/Select";

/**
 * Filter bar of the commit list: branch/tag picker, a search box (message, author or SHA) and an Author filter. Controlled; the
 * parent debounces and sends them as `q` and `author` to the commits API.
 */
export function CommitFilters({ refName, names, onRef, q, onQ, author, onAuthor }: { refName: string; names: string[]; onRef: (v: string) => void; q: string; onQ: (v: string) => void; author: string; onAuthor: (v: string) => void }) {
  const list = refName && !names.includes(refName) ? [refName, ...names] : names;
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2">
      <Select label="Branch or tag" value={refName} onChange={onRef} placeholder="Branch…" className="min-w-40" options={list.map((n) => ({ value: n, label: n }))} />
      <Input aria-label="Search commits" placeholder="Search message, author or SHA…" value={q} onChange={(e) => onQ(e.target.value)} className="w-64" />
      <Input aria-label="Author" placeholder="Author" value={author} onChange={(e) => onAuthor(e.target.value)} className="w-40" />
    </div>
  );
}
