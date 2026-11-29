import { act, renderHook, waitFor } from "@testing-library/react";
import { useJobLogs } from "./useJobLogs";

class FakeES {
  static last: FakeES;
  l: Record<string, (e: MessageEvent) => void> = {};
  onerror: (() => void) | null = null;
  closed = false;
  constructor(public url: string) { FakeES.last = this; }
  addEventListener(n: string, f: (e: MessageEvent) => void) { this.l[n] = f; }
  close() { this.closed = true; }
  emit(n: string, d: unknown) { this.l[n]?.({ data: JSON.stringify(d) } as MessageEvent); }
}
const ln = (n: number) => ({ n, step: 0, ts: "", stream: "stdout", text: `l${n}` });

afterEach(() => { vi.restoreAllMocks(); });

it("pages a finished Job through the JSON API", async () => {
  const pages = [{ lines: [ln(1), ln(2)], next: 2, complete: false }, { lines: [ln(3)], next: 3, complete: true }];
  vi.stubGlobal("fetch", vi.fn(async () => ({ ok: true, status: 200, text: async () => JSON.stringify(pages.shift()), headers: new Headers() })));
  const { result } = renderHook(() => useJobLogs("J1", 1, false));
  await waitFor(() => expect(result.current.loading).toBe(false));
  expect(result.current.lines.map((l) => l.n)).toEqual([1, 2, 3]);
});

it("tails SSE, drops duplicates, resets on attempt and closes on end", () => {
  vi.stubGlobal("EventSource", FakeES);
  const { result } = renderHook(() => useJobLogs("J1", 1, true));
  expect(FakeES.last.url).toContain("follow=1");
  act(() => { FakeES.last.emit("line", ln(1)); FakeES.last.emit("line", ln(2)); FakeES.last.emit("line", ln(2)); });
  expect(result.current.lines.map((l) => l.n)).toEqual([1, 2]);
  act(() => FakeES.last.emit("attempt", { attempt: 2 }));
  expect(result.current.lines).toEqual([]);
  act(() => FakeES.last.emit("end", {}));
  expect(FakeES.last.closed).toBe(true);
});
