import { render, screen } from "@testing-library/react";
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
