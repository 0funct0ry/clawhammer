import { Button } from "./Button";

/** Prev/Next pager with "Page X of Y". `page` is 1-based; buttons disable at the ends. role="navigation". */
export function Pagination({ page, pageCount, onChange }: { page: number; pageCount: number; onChange: (p: number) => void }) {
  return (
    <nav aria-label="Pagination" className="flex items-center justify-center gap-3 py-3 text-xs text-muted-foreground">
      <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>Previous</Button>
      <span aria-current="page">Page {page} of {pageCount}</span>
      <Button variant="outline" size="sm" disabled={page >= pageCount} onClick={() => onChange(page + 1)}>Next</Button>
    </nav>
  );
}
