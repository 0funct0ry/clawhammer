import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminDeletedRepos } from "./AdminDeletedRepos";

it("lists deleted Repositories and restores one by id", async () => {
  const calls = mockFetch({ "GET /api/v1/admin/repos-deleted": { body: { repos: [{ id: "r1", owner: "sarah", name: "gone", visibility: "private" }] } }, "POST /api/v1/admin/repos/r1/restore": { body: {} } });
  render(<AdminDeletedRepos />);
  await userEvent.click(await screen.findByRole("button", { name: "Restore sarah/gone" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/admin/repos/r1/restore")).toBe(true));
});
