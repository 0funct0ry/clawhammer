import { act, renderHook } from "@testing-library/react";
import { useClientTable } from "./useClientTable";

const rows = Array.from({ length: 45 }, (_, i) => ({ n: `item${String(i).padStart(2, "0")}`, v: i }));

it("filters, sorts and paginates, returning to page 1 on a new search", () => {
  const { result } = renderHook(() => useClientTable(rows, (r) => r.n, { name: (a, b) => a.n.localeCompare(b.n), high: (a, b) => b.v - a.v }, 20));
  expect(result.current.rows).toHaveLength(20);
  expect(result.current.pageCount).toBe(3);
  act(() => result.current.setPage(3));
  expect(result.current.rows).toHaveLength(5);
  act(() => result.current.setSort("high"));
  expect(result.current.page).toBe(1);
  expect(result.current.rows[0]!.v).toBe(44);
  act(() => result.current.setQ("item4"));
  expect(result.current.total).toBe(5);
  expect(result.current.pageCount).toBe(1);
});
