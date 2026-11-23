import type { ReactNode } from "react";
import { cn } from "./cn";

export type Column<T> = { key: string; header: ReactNode; render?: (row: T) => ReactNode; className?: string };

/** Data table. `columns` describe header + cell renderer; `rows` need a stable `rowKey`. Shows `empty` when there are no rows. */
export function Table<T>({ columns, rows, rowKey, empty, caption }: { columns: Column<T>[]; rows: T[]; rowKey: (r: T) => string; empty?: ReactNode; caption?: string }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-[13px]">
        {caption && <caption className="sr-only">{caption}</caption>}
        <thead>
          <tr>{columns.map((c) => <th key={c.key} scope="col" className={cn("border-b border-border px-3 py-2 text-left text-xs font-semibold text-muted-foreground", c.className)}>{c.header}</th>)}</tr>
        </thead>
        <tbody>
          {rows.length === 0 && <tr><td colSpan={columns.length} className="px-3 py-6 text-center text-muted-foreground">{empty ?? "No rows"}</td></tr>}
          {rows.map((r) => (
            <tr key={rowKey(r)} className="border-b border-border-subtle last:border-0 hover:bg-accent/50">
              {columns.map((c) => <td key={c.key} className={cn("px-3 py-2", c.className)}>{c.render ? c.render(r) : String((r as Record<string, unknown>)[c.key] ?? "")}</td>)}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
