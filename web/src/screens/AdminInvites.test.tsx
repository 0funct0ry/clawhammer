import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { AdminInvites } from "./AdminInvites";
import { mockFetch } from "../test-utils/mockFetch";

it("lists invites and creates a link shown in the dialog", async () => {
  let items: unknown[] = [];
  const calls = mockFetch({
    "GET /api/v1/admin/invites": () => ({ body: { items } }),
    "POST /api/v1/admin/invites": () => { items = [{ id: "i1", created_at: new Date().toISOString(), expires_at: new Date(Date.now() + 1e8).toISOString() }]; return { status: 201, body: { url: "http://h/register?invite=tok", path: "/register?invite=tok" } }; },
  });
  render(<AdminInvites />);
  expect(await screen.findByText("No invites yet")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Create invite link"));
  expect(await screen.findByLabelText("Invite URL")).toHaveValue("http://h/register?invite=tok");
  await waitFor(() => expect(calls.filter((c) => c.key === "GET /api/v1/admin/invites")).toHaveLength(2));
  expect(await screen.findByText("open")).toBeInTheDocument();
});

it("revokes an open invite", async () => {
  const calls = mockFetch({
    "GET /api/v1/admin/invites": { body: { items: [{ id: "i1", created_at: new Date().toISOString(), expires_at: new Date(Date.now() + 1e8).toISOString() }] } },
    "DELETE /api/v1/admin/invites/i1": { status: 204 },
  });
  render(<AdminInvites />);
  fireEvent.click(await screen.findByText("Revoke"));
  await waitFor(() => expect(calls.some((c) => c.key === "DELETE /api/v1/admin/invites/i1")).toBe(true));
});
