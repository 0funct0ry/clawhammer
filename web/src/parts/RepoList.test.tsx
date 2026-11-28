import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { RepoList } from "./RepoList";

const r = (id: string, name: string, over = {}) => ({ id, owner: "acme", name, description: "", visibility: "private", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "", ...over });

it("filters by search text and by kind", async () => {
  mockFetch({ "GET /api/v1/repos": { body: { repos: [r("1", "api"), r("2", "web", { is_fork: true })] } } });
  render(<Router><RepoList /></Router>);
  expect(await screen.findByRole("link", { name: /acme\/\s*api/ })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "Forks" }));
  expect(screen.queryByRole("link", { name: /acme\/\s*api/ })).toBeNull();
  expect(screen.getByRole("link", { name: /acme\/\s*web/ })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "All" }));
  await userEvent.type(screen.getByLabelText("Find a repository"), "api");
  expect(screen.queryByRole("link", { name: /acme\/\s*web/ })).toBeNull();
});

it("shows the empty state", async () => {
  mockFetch({ "GET /api/v1/repos": { body: { repos: [] } } });
  render(<Router><RepoList /></Router>);
  expect(await screen.findByText("No Repositories yet")).toBeInTheDocument();
});
