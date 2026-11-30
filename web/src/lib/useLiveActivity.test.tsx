import { act, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { StreamContext } from "../components/EventStreamProvider";
import { EventStreamClient } from "./eventStream";
import { useLiveActivity } from "./useLiveActivity";

class Fake { static last: Fake; onopen: (() => void) | null = null; onerror: (() => void) | null = null; h: Record<string, (e: { data: string; lastEventId?: string }) => void> = {}; constructor(public url: string) { Fake.last = this; } addEventListener(t: string, f: (e: { data: string; lastEventId?: string }) => void) { this.h[t] = f; } close() {} }
const send = (n: number) => act(() => { Fake.last.h["comment.created"]!({ data: JSON.stringify({ id: String(Math.random()), type: "comment.created", repo: "a/b", data: { number: n } }), lastEventId: "x" }); });

function Probe({ refresh }: { refresh: () => void }) {
  const live = useLiveActivity({ types: ["comment.*"], repo: "a/b" }, refresh, (e) => e.data.number === 7);
  return <div><textarea aria-label="reply" /><span>{live.pending ? "pending" : "idle"}</span></div>;
}
const mount = (refresh: () => void) => {
  const client = new EventStreamClient((u) => new Fake(u) as never);
  return render(<StreamContext.Provider value={{ client, status: "live" }}><Probe refresh={refresh} /></StreamContext.Provider>);
};

it("refreshes at once when idle, ignoring other subjects", () => {
  const refresh = vi.fn();
  mount(refresh);
  send(8);
  expect(refresh).not.toHaveBeenCalled();
  send(7);
  expect(refresh).toHaveBeenCalledTimes(1);
});

it("holds back while the reader is composing and shows pending instead", () => {
  const refresh = vi.fn();
  mount(refresh);
  screen.getByLabelText("reply").focus();
  send(7);
  expect(refresh).not.toHaveBeenCalled();
  expect(screen.getByText("pending")).toBeInTheDocument();
});
