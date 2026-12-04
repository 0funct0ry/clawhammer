import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminMirrors } from "./AdminMirrors";

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/admin/mirrors": { body: { items: [] } } });
  render(<AdminMirrors />);
  expect(await screen.findByText("No Mirrors yet")).toBeInTheDocument();
});

it("lists failing Mirrors first with their repository and error", async () => {
  const base = { direction: "pull", enabled: true, last_sync_at: null, last_error: "", consecutive_failures: 0 };
  mockFetch({ "GET /api/v1/admin/mirrors": { body: { items: [{ ...base, id: "a", repo: "o/ok", status: "idle" }, { ...base, id: "b", repo: "o/bad", status: "failed", last_error: "boom" }] } } });
  render(<AdminMirrors />);
  const rows = await screen.findAllByRole("row");
  expect(rows[1]).toHaveTextContent("o/bad");
  expect(rows[1]).toHaveTextContent("boom");
});
