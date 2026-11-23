import { renderHook, waitFor } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { pushRecent, useJump } from "./useJump";

it("returns recents for an empty query and server hits plus an Explore action for text", async () => {
  localStorage.clear();
  pushRecent({ label: "acme/old", to: "/acme/old" });
  const go = vi.fn();
  mockFetch({ "GET /api/v1/explore/repos": { body: { repos: [{ owner: "acme", name: "demo" }] } }, "GET /api/v1/search/issues": { body: { issues: [{ owner: "acme", repo: "demo", number: 7, kind: "pr", title: "Fix" }] } } });
  const { result, rerender } = renderHook(({ q }) => useJump(q, true, go), { initialProps: { q: "" } });
  expect(result.current.map((c) => c.label)).toEqual(["acme/old"]);
  rerender({ q: "demo" });
  await waitFor(() => expect(result.current.map((c) => c.label)).toContain("acme/demo#7 Fix"));
  expect(result.current.some((c) => c.label.startsWith("Search Explore"))).toBe(true);
  result.current.find((c) => c.label === "acme/demo#7 Fix")?.run();
  expect(go).toHaveBeenCalledWith("/acme/demo/pulls/7");
});
