import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { Router } from "../router/Router";
import { Notifications } from "./Notifications";

const n = (i: number, state = "unread") => ({ id: `n${i}`, repo: "a/b", subject_kind: "issue", subject_ref: `a/b#${i}`, reason: "mention", title: `Thing ${i}`, url: `/a/b/issues/${i}`, state, pinned: false, actor: "bob", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" });
const mount = () => render(<Router><Notifications /></Router>);

it("shows the heading and the empty state", async () => {
  mockFetch({ "GET /api/v1/user/notifications": { body: { items: [], next_cursor: "" } } });
  mount();
  expect(screen.getByRole("heading", { name: "Notifications" })).toBeInTheDocument();
  expect(await screen.findByText("You're all caught up")).toBeInTheDocument();
});

it("moves with j/k, marks read with r and done with e", async () => {
  let items = [n(1), n(2)];
  const calls = mockFetch({
    "GET /api/v1/user/notifications": () => ({ body: { items, next_cursor: "" } }),
    "PATCH /api/v1/user/notifications/n2": () => { items = [n(1)]; return { body: {} }; },
    "PATCH /api/v1/user/notifications/n1": () => ({ body: {} }),
  });
  mount();
  await screen.findByText("Thing 1");
  await userEvent.keyboard("j");
  await waitFor(() => expect(screen.getByText("Thing 2").closest("li")).toHaveAttribute("data-active", "true"));
  await userEvent.keyboard("e");
  await waitFor(() => expect(screen.queryByText("Thing 2")).not.toBeInTheDocument());
  const patch = calls.find((c) => c.key === "PATCH /api/v1/user/notifications/n2")!;
  expect(JSON.parse(String(patch.init?.body))).toEqual({ state: "done" });
  await userEvent.keyboard("r");
  await waitFor(() => expect(calls.some((c) => c.key === "PATCH /api/v1/user/notifications/n1")).toBe(true));
});

it("bulk-selects rows and marks them done; Mark all read calls the bulk endpoint", async () => {
  const calls = mockFetch({
    "GET /api/v1/user/notifications": { body: { items: [n(1), n(2)], next_cursor: "" } },
    "PATCH /api/v1/user/notifications/n1": { body: {} }, "PATCH /api/v1/user/notifications/n2": { body: {} },
    "PUT /api/v1/user/notifications": { body: { updated: 2 } },
  });
  mount();
  await screen.findByText("Thing 1");
  await userEvent.click(screen.getByRole("checkbox", { name: "Select all" }));
  await userEvent.click(screen.getByRole("button", { name: "Done" }));
  await waitFor(() => expect(calls.filter((c) => c.key.startsWith("PATCH")).length).toBe(2));
  await userEvent.click(await screen.findByRole("button", { name: "Mark all read" }));
  await waitFor(() => expect(calls.some((c) => c.key === "PUT /api/v1/user/notifications")).toBe(true));
});
