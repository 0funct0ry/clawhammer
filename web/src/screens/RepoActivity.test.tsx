import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { RepoActivity } from "./RepoActivity";

const doc = {
  period: "week", since: "2026-11-16T00:00:00Z", branch: "main", commits: 3, authors: 1,
  daily: [{ date: "2026-11-22", commits: 3 }], contributors: [{ name: "Ann", email: "a@x", commits: 3 }], frequency: [{ week: "2026-11-16", commits: 3 }],
  pulls_merged: 1, pulls_opened: 2, issues_closed: 0, issues_opened: 4, summary: "In the past week, 1 pull request was merged.",
};

it("shows Pulse, then Contributors, and re-queries when the period changes", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/activity": { body: doc } });
  render(<Router><RepoActivity owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("In the past week, 1 pull request was merged.")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Contributors" }));
  expect(screen.getByText("Ann")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("combobox", { name: "Period" }));
  await userEvent.click(screen.getByRole("option", { name: /Period: 1 month/ }));
  await screen.findByText("Ann");
  expect(calls.filter((c) => c.key.endsWith("/activity")).length).toBe(2);
});
