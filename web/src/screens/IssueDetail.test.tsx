import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { sessionStore } from "../lib/session";
import { repoBody } from "./browseScreens.fixtures";
import { bug, doc } from "./issues.fixtures";
import { IssueDetail } from "./IssueDetail";

const routes = (extra = {}) => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/issues/1": { body: doc() },
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug] } },
  "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } },
  "GET /api/v1/mentionables": { body: { principals: [] } },
  ...extra,
});

afterEach(() => sessionStore.set({ status: "anon" }));

it("shows the Issue, its comment and its timeline event", async () => {
  mockFetch(routes());
  render(<Router><IssueDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  expect(await screen.findByRole("heading", { name: /Retry is flaky/ })).toBeInTheDocument();
  expect(screen.getByText("on it")).toBeInTheDocument();
  expect(screen.getByText(/added the bug label/)).toBeInTheDocument();
  expect(screen.getByText("Sign in to comment.")).toBeInTheDocument();
});

it("posts a comment and closes the Issue", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({
    "POST /api/v1/repos/bob/atlas-api/issues/1/comments": { status: 201, body: {} },
    "PATCH /api/v1/repos/bob/atlas-api/issues/1": { body: doc() },
  }));
  render(<Router><IssueDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  await userEvent.type(await screen.findByLabelText("Comment"), "thanks");
  await userEvent.click(screen.getByRole("button", { name: "Comment" }));
  await userEvent.click(await screen.findByRole("button", { name: "Close as completed" }));
  const keys = calls.map((c) => c.key);
  expect(keys).toContain("POST /api/v1/repos/bob/atlas-api/issues/1/comments");
  const patch = calls.find((c) => c.key.startsWith("PATCH"))!;
  expect(JSON.parse(String(patch.init?.body))).toEqual({ state: "closed", state_reason: "completed" });
});

it("renders the 404 page for a missing Issue", async () => {
  mockFetch(routes({ "GET /api/v1/repos/bob/atlas-api/issues/1": { status: 404, body: { rule: "issue.not_found", detail: "issue not found" } } }));
  render(<Router><IssueDetail owner="bob" repo="atlas-api" n={1} /></Router>);
  expect(await screen.findByText("This page does not exist.")).toBeInTheDocument();
});
