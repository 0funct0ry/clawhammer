import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminStorage } from "./AdminStorage";

it("shows disk usage and orphaned directories", async () => {
  mockFetch({ "GET /api/v1/admin/storage": { body: { repos: 2, repo_bytes: 1048576, orphans: 1 } } });
  render(<AdminStorage />);
  expect(await screen.findByText("1.0 MB")).toBeInTheDocument();
  expect(screen.getByText("Orphaned directories")).toBeInTheDocument();
});
