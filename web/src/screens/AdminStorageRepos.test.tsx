import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminStorageRepos } from "./AdminStorageRepos";

it("lists the largest Repositories with sizes", async () => {
  mockFetch({ "GET /api/v1/admin/repos": { body: { total: 1, repos: [{ owner: "sarah", name: "atlas", visibility: "public", size_bytes: 2097152 }] } } });
  render(<AdminStorageRepos />);
  expect(await screen.findByText("sarah/atlas")).toBeInTheDocument();
  expect(screen.getByText("2.0 MB")).toBeInTheDocument();
});

it("says so when there are no Repositories", async () => {
  mockFetch({ "GET /api/v1/admin/repos": { body: { total: 0, repos: [] } } });
  render(<AdminStorageRepos />);
  expect(await screen.findByText("No Repositories yet.")).toBeInTheDocument();
});
