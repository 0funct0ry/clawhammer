import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminAudit } from "./AdminAudit";

it("lists audit entries and shows an empty state with none", async () => {
  mockFetch({ "GET /api/v1/admin/audit": { body: { entries: [{ id: "1", actor: "boss", action: "auth.sign_in", subject: "boss", decision: "allow", rule: "", ip: "1.2.3.4", at: "2026-01-01T00:00:00Z" }] } } });
  const { unmount } = render(<AdminAudit />);
  expect(await screen.findByText("auth.sign_in")).toBeInTheDocument();
  unmount();
  mockFetch({ "GET /api/v1/admin/audit": { body: { entries: [] } } });
  render(<AdminAudit />);
  expect(await screen.findByText("No audit entries yet")).toBeInTheDocument();
});

it("filters by actor and decision, and shows who an Agent acted for", async () => {
  const calls = mockFetch({ "GET /api/v1/admin/audit": { body: { entries: [{ id: "1", actor: "scout", on_behalf_of: "daniel", action: "repo.write", subject: "a/b", decision: "deny", rule: "agent.capability", ip: "", at: "2026-01-01T00:00:00Z" }] } } });
  render(<AdminAudit />);
  expect(await screen.findByText("scout (for @daniel)")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Filter by actor"), "scout");
  await userEvent.click(screen.getByRole("combobox", { name: "Decision" }));
  await userEvent.click(screen.getByRole("option", { name: "deny" }));
  const last = calls[calls.length - 1].key;
  expect(last).toContain("GET /api/v1/admin/audit");
  const urls = (fetch as unknown as { mock: { calls: string[][] } }).mock.calls.map((c) => c[0]);
  expect(urls[urls.length - 1]).toMatch(/actor=scout/);
  expect(urls[urls.length - 1]).toMatch(/decision=deny/);
});
