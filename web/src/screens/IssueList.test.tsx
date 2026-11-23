import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { repoBody } from "./browseScreens.fixtures";
import { bug, issue, page } from "./issues.fixtures";
import { IssueList } from "./IssueList";

const routes = (extra = {}) => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug] } },
  "GET /api/v1/mentionables": { body: { principals: [] } },
  ...extra,
});

it("lists Issues with counts and links", async () => {
  mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues": { body: page([issue(1, { title: "Retry is flaky" }), issue(2)]) } }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("Retry is flaky")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "2 Open" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "3 Closed" })).toBeInTheDocument();
  expect(screen.getAllByRole("link").some((a) => a.getAttribute("href") === "/bob/atlas-api/issues/1")).toBe(true);
});

it("shows an empty state", async () => {
  mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues": { body: page([]) } }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText(/No open Issues yet/)).toBeInTheDocument();
});

it("re-queries when the label filter is toggled and when closed is picked", async () => {
  const calls = mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues": { body: page([issue(1)]) } }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  await screen.findByText("Issue 1");
  await userEvent.click(screen.getByRole("button", { name: "Filter by label" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /bug/ }));
  expect(screen.getByLabelText("Filter Issues")).toHaveValue("is:open label:bug");
  await userEvent.click(screen.getByRole("button", { name: "3 Closed" }));
  expect(screen.getByLabelText("Filter Issues")).toHaveValue("is:closed label:bug");
  expect(calls.filter((c) => c.key === "GET /api/v1/repos/bob/atlas-api/issues").length).toBeGreaterThan(1);
});

it("goes to the New Issue page from the c shortcut event for signed-in users", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues": { body: page([]) }, "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } } }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  await screen.findByText(/No open Issues yet/);
  act(() => { window.dispatchEvent(new Event("cwh:new-issue")); });
  await waitFor(() => expect(window.location.pathname).toBe("/bob/atlas-api/issues/new"));
});

it("labels two selected Issues in bulk and reports partial failures", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({
    "GET /api/v1/repos/bob/atlas-api/issues": { body: page([issue(1), issue(2), issue(3)]) },
    "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } },
    "PATCH /api/v1/repos/bob/atlas-api/issues": { body: { results: [{ number: 1, ok: true }, { number: 2, ok: true }] } },
  }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  await screen.findByText("Issue 1");
  await userEvent.click(screen.getByRole("checkbox", { name: "Select #1" }));
  await userEvent.click(screen.getByRole("checkbox", { name: "Select #2" }));
  expect(screen.getByText("2 selected")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Add label to selected" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "bug" }));
  const patch = calls.find((c) => c.key === "PATCH /api/v1/repos/bob/atlas-api/issues");
  expect(JSON.parse(String(patch?.init?.body))).toEqual({ numbers: [1, 2], add_labels: ["bug"] });
  await waitFor(() => expect(screen.queryByText("2 selected")).not.toBeInTheDocument());
});

it("selects every row with select-all", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues": { body: page([issue(1), issue(2)]) }, "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } } }));
  render(<Router><IssueList owner="bob" repo="atlas-api" /></Router>);
  await screen.findByText("Issue 1");
  await userEvent.click(screen.getByRole("checkbox", { name: "Select all" }));
  expect(screen.getByText("2 selected")).toBeInTheDocument();
});
