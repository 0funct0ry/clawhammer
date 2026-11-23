import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { FileCommitCard } from "./FileCommitCard";

const p = { name: "Ann", email: "a@x", when: "2026-01-01T00:00:00Z" };

it("shows the latest commit touching the file", async () => {
  mockFetch({ "GET /api/v1/repos/a/b/commits": { body: { ref: "main", items: [{ sha: "c".repeat(40), subject: "Fix it", author: p, committer: p, parents: [], signed: false }] } } });
  render(<Router><FileCommitCard owner="a" repo="b" base="/a/b" commit={"d".repeat(40)} path="x.go" /></Router>);
  expect(await screen.findByText("Fix it")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "ccccccc" })).toHaveAttribute("href", `/a/b/commit/${"c".repeat(40)}`);
});

it("renders nothing without a commit", async () => {
  mockFetch({ "GET /api/v1/repos/a/b/commits": { body: { ref: "main", items: [] } } });
  const { container } = render(<Router><FileCommitCard owner="a" repo="b" base="/a/b" commit="main" path="x.go" /></Router>);
  expect(container).toBeEmptyDOMElement();
});
