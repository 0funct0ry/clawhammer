import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminRepos } from "./AdminRepos";

it("lists Repositories with size and deletes one after the typed confirmation", async () => {
  const calls = mockFetch({
    "GET /api/v1/admin/repos": { body: { repos: [{ owner: "sarah", name: "atlas", visibility: "public", size_bytes: 5000, created_at: "2026-01-01T00:00:00Z" }], total: 1, page: 1, per: 25 } },
    "DELETE /api/v1/admin/repos/sarah/atlas": { status: 204 },
  });
  render(<Router><AdminRepos /></Router>);
  expect(await screen.findByText("sarah/atlas")).toBeInTheDocument();
  expect(screen.getByText("4.9 KB")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Delete sarah/atlas" }));
  const ok = screen.getAllByRole("button", { name: "Delete" }).at(-1)!;
  expect(ok).toBeDisabled();
  await userEvent.type(screen.getByRole("textbox", { name: /Type/ }), "sarah/atlas");
  await userEvent.click(ok);
  expect(calls.some((c) => c.key === "DELETE /api/v1/admin/repos/sarah/atlas")).toBe(true);
});
