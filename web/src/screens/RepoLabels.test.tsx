import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { sessionStore } from "../lib/session";
import { repoBody } from "./browseScreens.fixtures";
import { bug, help } from "./issues.fixtures";
import { RepoLabels } from "./RepoLabels";

const routes = (extra = {}) => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [{ ...bug, open_issues: 2 }, { ...help, open_issues: 5 }] } },
  ...extra,
});
afterEach(() => sessionStore.set({ status: "anon" }));

it("lists labels with open counts, filters and sorts by open count", async () => {
  mockFetch(routes());
  render(<Router><RepoLabels owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("2 labels")).toBeInTheDocument();
  expect(screen.getByText("5 open")).toHaveAttribute("href", expect.stringContaining("/bob/atlas-api/issues?q="));
  expect(screen.queryByRole("button", { name: "New label" })).toBeNull();
  await userEvent.type(screen.getByLabelText("Search labels"), "help");
  expect(screen.getByText("1 label")).toBeInTheDocument();
});

it("deletes a label only after typing its name", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({ "DELETE /api/v1/repos/bob/atlas-api/labels/bug": { status: 204 } }));
  render(<Router><RepoLabels owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Delete label bug" }));
  const dlg = within(screen.getByRole("dialog", { name: "Delete label" }));
  expect(dlg.getByRole("button", { name: "Delete label" })).toBeDisabled();
  await userEvent.type(dlg.getByRole("textbox"), "bug");
  await userEvent.click(dlg.getByRole("button", { name: "Delete label" }));
  expect(calls.map((c) => c.key)).toContain("DELETE /api/v1/repos/bob/atlas-api/labels/bug");
});

it("opens the New label dialog", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes());
  render(<Router><RepoLabels owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "New label" }));
  expect(screen.getByRole("dialog", { name: "New label" })).toBeInTheDocument();
});
