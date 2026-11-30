import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { Router } from "../router/Router";
import { NotificationBell } from "./NotificationBell";

const n = (i: number) => ({ id: `n${i}`, repo: "a/b", subject_kind: "issue", subject_ref: "a/b#1", reason: "mention", title: `Thing ${i}`, url: "/a/b/issues/1", state: "unread", pinned: false, actor: "bob", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" });
const mount = () => render(<Router><NotificationBell /></Router>);

it("hides the badge at zero", async () => {
  mockFetch({ "GET /api/v1/user/notifications/count": { body: { unread: 0 } }, "GET /api/v1/user/notifications": { body: { items: [], next_cursor: "" } } });
  mount();
  expect(await screen.findByRole("button", { name: "Notifications" })).toBeInTheDocument();
});

it("shows the count, caps at 99+, and lists the latest in the dropdown", async () => {
  mockFetch({ "GET /api/v1/user/notifications/count": { body: { unread: 120 } }, "GET /api/v1/user/notifications": { body: { items: [n(1), n(2)], next_cursor: "" } } });
  mount();
  const bell = await screen.findByRole("button", { name: "Notifications, 99+ unread" });
  expect(bell).toHaveTextContent("99+");
  await userEvent.click(bell);
  expect(await screen.findByRole("menuitem", { name: "Thing 1" })).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: "View all notifications" })).toBeInTheDocument();
});
