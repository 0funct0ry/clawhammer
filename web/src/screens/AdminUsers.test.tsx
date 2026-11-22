import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { AdminUsers } from "./AdminUsers";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const u = (username: string, admin = false, extra = {}) => ({ id: username, username, display_name: username.toUpperCase(), email: `${username}@x.io`, is_site_admin: admin, created_at: "", ...extra });

it("lists users and promotes / disables others but never offers actions on yourself", async () => {
  sessionStore.set({ status: "authed", user: u("boss", true) });
  const calls = mockFetch({
    "GET /api/v1/admin/users": { body: { items: [u("boss", true), u("bob"), u("eve", false, { disabled_at: "2026-01-01T00:00:00Z" })] } },
    "POST /api/v1/admin/users/bob/promote": { status: 204 },
    "POST /api/v1/admin/users/eve/enable": { status: 204 },
  });
  render(<AdminUsers />);
  expect(await screen.findByText("@bob")).toBeInTheDocument();
  expect(screen.getAllByText("Make admin")).toHaveLength(2);
  expect(screen.getAllByText(/^(Disable|Enable)$/)).toHaveLength(2);
  fireEvent.click(screen.getAllByText("Make admin")[0]!);
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/admin/users/bob/promote")).toBe(true));
  fireEvent.click(screen.getByText("Enable"));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/admin/users/eve/enable")).toBe(true));
});
