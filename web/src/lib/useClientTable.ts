import { useMemo, useState } from "react";

/**
 * Search, sort and pagination over an in-memory list. `text(row)` is what the search box matches (case-insensitive),
 * `sorters` maps a sort key to a comparator. Returns the current page of rows plus state and setters; changing the
 * search or sort returns to page 1.
 */
export function useClientTable<T>(rows: T[], text: (r: T) => string, sorters: Record<string, (a: T, b: T) => number>, per = 20, initialSort = Object.keys(sorters)[0] ?? "") {
  const [q, setQ] = useState("");
  const [sort, setSort] = useState(initialSort);
  const [page, setPage] = useState(1);
  const filtered = useMemo(() => {
    const n = q.trim().toLowerCase();
    const out = n ? rows.filter((r) => text(r).toLowerCase().includes(n)) : [...rows];
    const cmp = sorters[sort];
    return cmp ? out.sort(cmp) : out;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rows, q, sort]);
  const pageCount = Math.max(1, Math.ceil(filtered.length / per));
  const cur = Math.min(page, pageCount);
  return { q, setQ: (v: string) => { setQ(v); setPage(1); }, sort, setSort: (v: string) => { setSort(v); setPage(1); }, page: cur, setPage, pageCount, total: filtered.length, rows: filtered.slice((cur - 1) * per, cur * per) };
}
