import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { SessionsPanel } from "./SessionsPanel";

it("marks this session and revokes another", async () => {
  const calls = mockFetch({
    "GET /api/v1/user/sessions": { body: { current: "s1", sessions: [{ id: "s1", ua: "Firefox", ip: "1.1.1.1", created_at: "2026-01-01T00:00:00Z", expires_at: "" }, { id: "s2", ua: "Chrome", ip: "2.2.2.2", created_at: "2026-01-02T00:00:00Z", expires_at: "" }] } },
    "DELETE /api/v1/user/sessions/s2": { status: 204 },
  });
  render(<SessionsPanel />);
  expect(await screen.findByText("This session")).toBeInTheDocument();
  expect(screen.getAllByRole("button", { name: /Revoke/ })).toHaveLength(1);
  await userEvent.click(screen.getByRole("button", { name: /Revoke session from 2.2.2.2/ }));
  expect(calls.some((c) => c.key === "DELETE /api/v1/user/sessions/s2")).toBe(true);
});
