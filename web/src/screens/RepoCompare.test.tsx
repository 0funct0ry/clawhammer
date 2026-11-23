import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { signInAs } from "../test-utils/session";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCompare } from "./RepoCompare";

const branch = (name: string) => ({ name, kind: "branch", sha, ahead: 0, behind: 0 });
const routes = (ahead = 1, mergeable = "clean") => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: { items: [branch("main"), branch("feature")] } },
  "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } },
  "GET /api/v1/repos/bob/atlas-api/compare/main...feature": { body: { base: "main", head: "feature", base_sha: sha, head_sha: sha, ahead, behind: 0, mergeable: ahead ? mergeable : undefined, contributors: ["Ann"], commits: [{ sha, subject: "feature work", author: person, committer: person, parents: [], signed: false }], files: [] } },
  "GET /api/v1/repos/bob/atlas-api/pulls/template": { body: { body: "" } },
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [{ id: "l1", name: "bug", color: "d73a4a", description: "" }] } },
  "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } },
  "GET /api/v1/mentionables": { body: { principals: [{ id: "p1", slug: "mira", kind: "user" }] } },
});

it("shows status, the summary strip and commits; visitors get no form", async () => {
  mockFetch(routes());
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByText("feature work")).toBeInTheDocument();
  expect(screen.getByText("Able to merge")).toBeInTheDocument();
  expect(screen.getByText("1 ahead")).toBeInTheDocument();
  expect(screen.getByRole("group", { name: "Summary" })).toHaveTextContent("1 commit0 files changed1 contributor");
  expect(screen.queryByRole("form", { name: "New Pull Request" })).toBeNull();
});

it("warns about conflicts", async () => {
  mockFetch(routes(1, "conflicts"));
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByText(/Can’t automatically merge/)).toBeInTheDocument();
});

it("creates a Pull Request with the title, draft flag and chosen label and reviewer, then opens it", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch({
    ...routes(),
    "POST /api/v1/repos/bob/atlas-api/pulls": { status: 201, body: { number: 7 } },
  });
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  await userEvent.type(await screen.findByLabelText("Pull Request title"), "Add feature");
  await userEvent.click(screen.getByLabelText("Create as draft"));
  await userEvent.click(screen.getByRole("button", { name: /Edit labels/ }));
  await userEvent.click(await screen.findByText("bug"));
  await userEvent.keyboard("{Escape}");
  await userEvent.click(screen.getByRole("button", { name: /Request reviewers/ }));
  await userEvent.click(await screen.findByText(/mira/));
  await userEvent.keyboard("{Escape}");
  await userEvent.click(screen.getByRole("button", { name: "Create draft Pull Request" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/bob/atlas-api/pulls")).toBe(true));
  const post = calls.find((c) => c.key === "POST /api/v1/repos/bob/atlas-api/pulls");
  expect(JSON.parse(String(post?.init?.body))).toMatchObject({ title: "Add feature", head: "feature", base: "main", draft: true, labels: ["bug"], reviewers: ["mira"] });
  await waitFor(() => expect(window.location.pathname).toBe("/bob/atlas-api/pulls/7"));
});

it("shows the server's refusal inline", async () => {
  signInAs({ username: "bob" });
  mockFetch({ ...routes(), "POST /api/v1/repos/bob/atlas-api/pulls": { status: 409, body: { rule: "pull.exists", detail: "an open Pull Request (#3) already exists for these branches" } } });
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Create Pull Request" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("already exists");
});

it("offers no form when the head has nothing new", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes(0));
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByText("Nothing to compare")).toBeInTheDocument();
  expect(screen.queryByRole("form", { name: "New Pull Request" })).toBeNull();
});

it("without a range asks for a compare branch", async () => {
  mockFetch(routes());
  render(<Router><RepoCompare owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("Pick a compare branch above.")).toBeInTheDocument();
});
