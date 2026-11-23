import { act, render, screen, waitFor } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { repoBody } from "./browseScreens.fixtures";
import { page } from "./issues.fixtures";
import { PullList } from "./PullList";
import { pull } from "./pulls.fixtures";

const routes = (list = page([pull(1, { title: "Add retry" }), pull(2)])) => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/pulls": { body: list },
  "GET /api/v1/repos/bob/atlas-api/pulls/template": { body: { body: "" } },
});

it("lists Pull Requests with branches and counts", async () => {
  mockFetch(routes());
  render(<Router><PullList owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("Add retry")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "2 Open" })).toBeInTheDocument();
  expect(screen.getAllByRole("link").some((a) => a.getAttribute("href") === "/bob/atlas-api/pulls/1")).toBe(true);
});

it("shows an empty state", async () => {
  mockFetch(routes(page([])));
  render(<Router><PullList owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText(/No open Pull Requests yet/)).toBeInTheDocument();
});

it("goes to Compare from the c shortcut event for signed-in users", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes(page([])));
  render(<Router><PullList owner="bob" repo="atlas-api" /></Router>);
  await screen.findByText(/No open Pull Requests yet/);
  act(() => { window.dispatchEvent(new Event("cwh:new-pull")); });
  await waitFor(() => expect(window.location.pathname).toBe("/bob/atlas-api/compare"));
});
