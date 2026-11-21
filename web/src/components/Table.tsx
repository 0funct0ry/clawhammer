import type { ReactNode } from "react";

export interface Column<T> { key: string; header: ReactNode; render: (row: T) => ReactNode; style?: React.CSSProperties }

/**
 * Mockup `table.t`. With `onRowClick` rows get `data-row`, so the global j/k/o
 * keys move through them like list rows.
 */
export function Table<T>({ columns, rows, onRowClick, head = true }: { columns: Column<T>[]; rows: T[]; onRowClick?: (row: T) => void; head?: boolean }) {
  return (
    <table className="t">
      {head && <thead><tr>{columns.map((c) => <th key={c.key} style={c.style}>{c.header}</th>)}</tr></thead>}
      <tbody>
        {rows.map((r, i) => (
          <tr key={i} data-row={onRowClick ? "" : undefined} onClick={onRowClick ? () => onRowClick(r) : undefined} style={onRowClick ? { cursor: "pointer" } : undefined}>
            {columns.map((c) => <td key={c.key} style={c.style}>{c.render(r)}</td>)}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
