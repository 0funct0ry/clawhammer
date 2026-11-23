import { Button } from "./Button";

/** Window of page numbers around `page`, always including the first and last page; `null` marks a gap. */
export function pageWindow(page: number, count: number): (number | null)[] {
  const keep = new Set([1, count, page - 1, page, page + 1].filter((n) => n >= 1 && n <= count));
  const out: (number | null)[] = [];
  let prev = 0;
  for (const n of [...keep].sort((a, b) => a - b)) {
    if (n - prev > 1) out.push(null);
    out.push(n);
    prev = n;
  }
  return out;
}

/** Numbered pager: Previous, a window of page-number buttons (current one has aria-current="page"), Next and "Page X of Y". `page` is 1-based; Previous/Next disable at the ends. role="navigation". */
export function Pagination({ page, pageCount, onChange }: { page: number; pageCount: number; onChange: (p: number) => void }) {
  return (
    <nav aria-label="Pagination" className="flex flex-wrap items-center justify-center gap-1.5 py-3 text-xs text-muted-foreground">
      <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>Previous</Button>
      {pageWindow(page, pageCount).map((n, k) => n === null
        ? <span key={`gap${k}`} aria-hidden className="px-1">…</span>
        : <Button key={n} variant={n === page ? "secondary" : "outline"} size="sm" aria-label={`Page ${n}`} aria-current={n === page ? "page" : undefined} onClick={() => onChange(n)}>{n}</Button>)}
      <Button variant="outline" size="sm" disabled={page >= pageCount} onClick={() => onChange(page + 1)}>Next</Button>
      <span className="ml-2">Page {page} of {pageCount}</span>
    </nav>
  );
}
