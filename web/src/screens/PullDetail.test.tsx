import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { repoBody } from "./browseScreens.fixtures";
import { PullDetail } from "./PullDetail";
import { compareDoc, pullDoc, status } from "./pulls.fixtures";

const api = "/api/v1/repos/bob/atlas-api";
const routes = (over = {}) => ({
  [`GET ${api}`]: { body: repoBody },
  [`GET ${api}/pulls/1`]: { body: pullDoc(1) },
  [`GET ${api}/pulls/1/status`]: { body: status() },
  [`GET ${api}/pulls/1/compare`]: { body: compareDoc },
  [`GET ${api}/labels`]: { body: { labels: [] } },
  ...over,
});

it("shows the title, state, branches, timeline and the merge box", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes());
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  expect(await screen.findByRole("heading", { name: /Add retry/ })).toBeInTheDocument();
  expect(screen.getByText("Open")).toBeInTheDocument();
  expect(screen.getByText("feat")).toBeInTheDocument();
  expect(await screen.findByText("looks good")).toBeInTheDocument();
  expect(screen.getByText(/pushed new commits/)).toBeInTheDocument();
  expect(await screen.findByRole("button", { name: "Create a merge commit" })).toBeEnabled();
});

it("renders the Files tab with the tree and diff, and the Commits tab", async () => {
  mockFetch(routes());
  const { unmount } = render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} tab="files" /></Router>);
  expect(await screen.findByRole("navigation", { name: "Changed files" })).toBeInTheDocument();
  expect(screen.getAllByText("retry.go").length).toBeGreaterThan(1);
  unmount();
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} tab="commits" /></Router>);
  expect(await screen.findByText("add retry")).toBeInTheDocument();
});

it("posts a comment through the Issue endpoint", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({ [`POST ${api}/issues/1/comments`]: { status: 201, body: {} } }));
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  await userEvent.type(await screen.findByLabelText("Comment"), "ship it");
  await userEvent.click(screen.getByRole("button", { name: "Comment" }));
  await waitFor(() => expect(calls.some((c) => c.key === `POST ${api}/issues/1/comments`)).toBe(true));
});

it("shows 404 for a missing Pull Request", async () => {
  mockFetch(routes({ [`GET ${api}/pulls/1`]: { status: 404, body: { rule: "pull.not_found", title: "Not found" } } }));
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});

it("edits the title and offers checkout commands under Code", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({ [`PATCH ${api}/pulls/1`]: { body: {} } }));
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Edit" }));
  await userEvent.clear(screen.getByLabelText("Pull Request title"));
  await userEvent.type(screen.getByLabelText("Pull Request title"), "Better retry");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(calls.some((c) => c.key === `PATCH ${api}/pulls/1`)).toBe(true));
  await userEvent.click(screen.getByRole("button", { name: "Check out this Pull Request" }));
  expect(screen.getByLabelText("Checkout with the CLI")).toHaveValue("clawhammer pr checkout 1 --repo bob/atlas-api");
  expect(screen.getByRole("tab", { name: /Files changed/ })).toBeInTheDocument();
});

it("the e key starts editing the title", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes({}));
  render(<Router><PullDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  await screen.findByRole("button", { name: "Edit" });
  await userEvent.keyboard("e");
  expect(await screen.findByLabelText("Pull Request title")).toBeInTheDocument();
});
