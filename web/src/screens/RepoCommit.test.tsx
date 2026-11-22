import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCommit } from "./RepoCommit";

it("shows the message, trailers and diff", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    [`GET /api/v1/repos/bob/atlas-api/commits/${sha}`]: { body: {
      sha, subject: "add B", body: "details", author: person, committer: person, parents: [], signed: false,
      trailers: [{ key: "Generated-by", value: "scout" }],
      files: [{ path: "a.go", status: "M", added: 1, deleted: 0, hunks: [{ old_start: 1, old_lines: 1, new_start: 1, new_lines: 2, lines: [{ kind: "+", new: 2, text: "func B() {}" }] }] }],
    } },
  });
  render(<Router><RepoCommit owner="bob" repo="atlas-api" sha={sha} /></Router>);
  expect(await screen.findByText("add B")).toBeInTheDocument();
  expect(screen.getByText("Generated-by: scout")).toBeInTheDocument();
  expect(screen.getByText(/func B/)).toBeInTheDocument();
  expect(screen.getByText(/none \(root commit\)/)).toBeInTheDocument();
});
