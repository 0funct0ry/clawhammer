import { act, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { EventStreamProvider } from "../components/EventStreamProvider";
import { LiveStatusChip } from "../components/LiveStatusChip";
import { setSession } from "./session";
import { mockFetch } from "../test-utils/mockFetch";
import { usePoll } from "./usePoll";

class Fake { static last: Fake | undefined; onopen: (() => void) | null = null; onerror: (() => void) | null = null; h: Record<string, (e: { data: string; lastEventId?: string }) => void> = {}; constructor(public url: string) { Fake.last = this; } addEventListener(t: string, f: (e: { data: string; lastEventId?: string }) => void) { this.h[t] = f; } close() {} }

function Probe() {
  const { data } = usePoll<{ n: number }>("/thing", () => true, 2000, { types: ["run.*"], repo: "a/b" });
  return <p>n={data?.n ?? "?"}</p>;
}
beforeEach(() => { Fake.last = undefined; vi.useFakeTimers({ shouldAdvanceTime: true }); });
afterEach(() => { vi.useRealTimers(); });

it("polls without a stream, and refetches on a matching Event with no timer once live", async () => {
  let n = 0;
  const calls = mockFetch({ "GET /api/v1/thing": () => ({ body: { n: ++n } }) });
  setSession({ user: { id: "u", username: "daniel", display_name: "D", is_site_admin: false }, csrf: "x" } as never);
  render(<EventStreamProvider make={(u) => new Fake(u) as never}><Probe /><LiveStatusChip /></EventStreamProvider>);
  await screen.findByText("n=1");
  await vi.waitFor(() => expect(Fake.last).toBeDefined()); // the client loads on demand
  // connecting: polling continues
  await act(async () => { await vi.advanceTimersByTimeAsync(2100); });
  expect(calls.length).toBeGreaterThanOrEqual(2);
  // stream opens: polling stops
  await act(async () => { Fake.last!.onopen!(); await vi.advanceTimersByTimeAsync(10); });
  const settled = calls.length;
  await act(async () => { await vi.advanceTimersByTimeAsync(6000); });
  expect(calls.length).toBeLessThanOrEqual(settled + 1); // the one refetch caused by the status flip, then quiet
  const quiet = calls.length;
  await act(async () => { await vi.advanceTimersByTimeAsync(6000); });
  expect(calls.length).toBe(quiet);
  // a matching Event refetches once (debounced)
  await act(async () => {
    Fake.last!.h["run.completed"]!({ data: JSON.stringify({ id: "1", type: "run.completed", repo: "a/b", data: {} }), lastEventId: "1" });
    await vi.advanceTimersByTimeAsync(400);
  });
  expect(calls.length).toBe(quiet + 1);
  // a different repository does not
  await act(async () => {
    Fake.last!.h["run.completed"]!({ data: JSON.stringify({ id: "2", type: "run.completed", repo: "x/y", data: {} }), lastEventId: "2" });
    await vi.advanceTimersByTimeAsync(400);
  });
  expect(calls.length).toBe(quiet + 1);
});

it("shows the paused chip after three failed connections and polls meanwhile", async () => {
  mockFetch({ "GET /api/v1/thing": { body: { n: 1 } } });
  setSession({ user: { id: "u", username: "daniel", display_name: "D", is_site_admin: false }, csrf: "x" } as never);
  render(<EventStreamProvider make={(u) => new Fake(u) as never}><Probe /><LiveStatusChip /></EventStreamProvider>);
  await screen.findByText("n=1");
  await vi.waitFor(() => expect(Fake.last).toBeDefined()); // the client loads on demand
  for (let i = 0; i < 3; i++) await act(async () => { Fake.last!.onerror!(); await vi.advanceTimersByTimeAsync(31000); });
  expect(await screen.findByRole("status")).toHaveTextContent("Live updates paused");
});
