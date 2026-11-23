import { fireEvent, render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCommits } from "./RepoCommits";

it("lists commits with the lane graph and pages on demand", async () => {
  let page = 0;
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/commits": () => (page++ === 0
      ? { body: { ref: "main", items: [{ sha, subject: "first", author: person, committer: person, parents: [], signed: false, graph: { col: 0, cols: 1, edges: [] } }], next_cursor: "1" } }
      : { body: { ref: "main", items: [{ sha: "b".repeat(40), subject: "second", author: person, committer: person, parents: [], signed: true, verification: "verified" }] } }),
  });
  render(<Router><RepoCommits owner="bob" repo="atlas-api" rest="main" /></Router>);
  expect(await screen.findByText("first")).toBeInTheDocument();
  expect(screen.getByTestId("lane-graph")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Load more"));
  expect(await screen.findByText("second")).toBeInTheDocument();
  expect(screen.getByText("Verified")).toBeInTheDocument();
});
