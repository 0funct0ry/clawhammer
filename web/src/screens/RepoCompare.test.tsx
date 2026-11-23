import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { signInAs } from "../test-utils/session";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCompare } from "./RepoCompare";

const routes = (ahead = 1) => ({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/compare/main...feature": { body: { base: "main", head: "feature", base_sha: sha, head_sha: sha, ahead, behind: 0, commits: [{ sha, subject: "feature work", author: person, committer: person, parents: [], signed: false }], files: [] } },
  "GET /api/v1/repos/bob/atlas-api/pulls/template": { body: { body: "" } },
});

it("shows ahead/behind and the commits; visitors get no Open Pull Request button", async () => {
  mockFetch(routes());
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByText("feature work")).toBeInTheDocument();
  expect(screen.getByText("1 ahead")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Open Pull Request" })).toBeNull();
});

it("signed-in users open the Pull Request dialog prefilled from the range", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes());
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Open Pull Request" }));
  expect(await screen.findByRole("dialog", { name: "Open Pull Request" })).toBeInTheDocument();
  expect(screen.getByLabelText("Head branch")).toHaveValue("feature");
  expect(screen.getByLabelText("Base branch")).toHaveValue("main");
});

it("disables the button when the head has nothing new", async () => {
  signInAs({ username: "bob" });
  mockFetch(routes(0));
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByRole("button", { name: "Open Pull Request" })).toBeDisabled();
});
