import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { EventStreamClient, type Envelope, type SourceLike } from "./eventStream";

class FakeSource implements SourceLike {
  static all: FakeSource[] = [];
  onopen: (() => void) | null = null;
  onerror: (() => void) | null = null;
  closed = false;
  handlers: Record<string, (e: { data: string; lastEventId?: string }) => void> = {};
  constructor(public url: string) { FakeSource.all.push(this); }
  addEventListener(t: string, f: (e: { data: string; lastEventId?: string }) => void) { this.handlers[t] = f; }
  close() { this.closed = true; }
  emit(type: string, id: string, repo = "a/b", data: Record<string, unknown> = {}) {
    const env: Envelope = { id, type, at: "", owner: "a", repo, actor: { slug: "x", kind: "user" }, data };
    this.handlers[type]?.({ data: JSON.stringify(env), lastEventId: id });
  }
}
const last = () => FakeSource.all[FakeSource.all.length - 1]!;
const mk = () => new EventStreamClient((u) => new FakeSource(u), () => 0.5); // jitter factor 1.0

beforeEach(() => { vi.useFakeTimers(); FakeSource.all = []; Object.defineProperty(document, "hidden", { value: false, configurable: true }); });
afterEach(() => vi.useRealTimers());

it("opens one stream with the union filter and fans out client-side", () => {
  const c = mk();
  const a = vi.fn(), b = vi.fn();
  c.subscribe({ types: ["run.*"], repo: "a/b" }, { event: a, reset: vi.fn() });
  c.subscribe({ types: ["issue.*"], repo: "a/c" }, { event: b, reset: vi.fn() });
  const src = last();
  expect(src.url).toBe("/api/v1/events?types=issue.*%2Crun.*&repo=a%2Fb&repo=a%2Fc");
  src.onopen!();
  expect(c.status).toBe("live");
  src.emit("run.started", "1", "a/b");
  src.emit("issue.opened", "2", "a/b"); // wrong repo for b, wrong type for a
  src.emit("issue.opened", "3", "a/c");
  expect(a).toHaveBeenCalledTimes(1);
  expect(b).toHaveBeenCalledTimes(1);
  expect(FakeSource.all.filter((s) => !s.closed)).toHaveLength(1); // one connection
});

it("drops the repo filter when any subscriber wants every repository", () => {
  const c = mk();
  c.subscribe({ types: ["run.*"], repo: "a/b" }, { event: vi.fn(), reset: vi.fn() });
  c.subscribe({ types: ["run.*"] }, { event: vi.fn(), reset: vi.fn() });
  expect(last().url).not.toContain("repo=");
});

it("reconnects with backoff 1s then 2s and resends the last event id", () => {
  const c = mk();
  c.subscribe({ types: ["*"] }, { event: vi.fn(), reset: vi.fn() });
  const first = last();
  first.onopen!();
  first.emit("push", "ID7");
  first.onerror!();
  expect(first.closed).toBe(true);
  vi.advanceTimersByTime(999);
  expect(FakeSource.all).toHaveLength(1);
  vi.advanceTimersByTime(1);
  expect(FakeSource.all).toHaveLength(2);
  expect(last().url).toContain("last_event_id=ID7");
  last().onerror!(); // second failure: 2 s
  vi.advanceTimersByTime(1999);
  expect(FakeSource.all).toHaveLength(2);
  vi.advanceTimersByTime(1);
  expect(FakeSource.all).toHaveLength(3);
});

it("pauses after 3 failures, keeps retrying, and recovers with a reset", () => {
  const c = mk();
  const reset = vi.fn();
  c.subscribe({ types: ["*"] }, { event: vi.fn(), reset });
  last().onopen!();
  const statuses: string[] = [];
  c.onStatus(() => statuses.push(c.status));
  for (let i = 0; i < 3; i++) { last().onerror!(); vi.advanceTimersByTime(30000); }
  expect(statuses).toContain("paused");
  expect(c.status).toBe("paused");
  last().onopen!();
  expect(c.status).toBe("live");
  expect(reset).toHaveBeenCalled(); // re-open after an outage refetches
});

it("backoff is capped at 30 s", () => {
  const c = mk();
  c.subscribe({ types: ["*"] }, { event: vi.fn(), reset: vi.fn() });
  for (let i = 0; i < 12; i++) { last().onerror!(); vi.advanceTimersByTime(30000); }
  const n = FakeSource.all.length;
  last().onerror!();
  vi.advanceTimersByTime(29999);
  expect(FakeSource.all).toHaveLength(n);
  vi.advanceTimersByTime(1);
  expect(FakeSource.all).toHaveLength(n + 1);
});

it("a reset frame tells every subscriber to refetch", () => {
  const c = mk();
  const r1 = vi.fn(), r2 = vi.fn();
  c.subscribe({ types: ["a"] }, { event: vi.fn(), reset: r1 });
  c.subscribe({ types: ["b"] }, { event: vi.fn(), reset: r2 });
  last().handlers["reset"]!({ data: "{}" });
  expect(r1).toHaveBeenCalled();
  expect(r2).toHaveBeenCalled();
});

it("closes after 60 s hidden and resumes with replay when shown", () => {
  const c = mk();
  c.subscribe({ types: ["*"] }, { event: vi.fn(), reset: vi.fn() });
  const s = last();
  s.onopen!();
  s.emit("push", "P1");
  Object.defineProperty(document, "hidden", { value: true, configurable: true });
  c.visibility(true);
  vi.advanceTimersByTime(59999);
  expect(s.closed).toBe(false);
  vi.advanceTimersByTime(1);
  expect(s.closed).toBe(true);
  expect(c.status).toBe("idle");
  Object.defineProperty(document, "hidden", { value: false, configurable: true });
  c.visibility(false);
  expect(FakeSource.all).toHaveLength(2);
  expect(last().url).toContain("last_event_id=P1");
});

it("returning before 60 s keeps the same connection", () => {
  const c = mk();
  c.subscribe({ types: ["*"] }, { event: vi.fn(), reset: vi.fn() });
  c.visibility(true);
  vi.advanceTimersByTime(30000);
  c.visibility(false);
  vi.advanceTimersByTime(60000);
  expect(FakeSource.all).toHaveLength(1);
  expect(last().closed).toBe(false);
});

it("reopens when the union filter changes and closes when nobody listens", () => {
  const c = mk();
  const off1 = c.subscribe({ types: ["run.*"] }, { event: vi.fn(), reset: vi.fn() });
  const first = last();
  c.subscribe({ types: ["issue.*"] }, { event: vi.fn(), reset: vi.fn() });
  expect(first.closed).toBe(true);
  expect(last().url).toContain("types=issue.*%2Crun.*");
  off1();
  expect(last().url).toContain("types=issue.*");
});
