import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import type { CommitDoc } from "../../lib/browse";
import { CommitRow } from "./CommitRow";

const person = { name: "Ann", email: "a@x", when: "2026-01-01T00:00:00Z" };
const c: CommitDoc = { sha: "a".repeat(40), subject: "Add pipeline", author: person, committer: person, parents: [], signed: false };

it("shows a red status linking to the commit, and none without a status", () => {
  const { rerender } = render(<Router><ul><CommitRow base="/o/r" commit={c} /></ul></Router>);
  expect(screen.queryByRole("img", { name: "err" })).toBeNull();
  rerender(<Router><ul><CommitRow base="/o/r" commit={{ ...c, status: "failure" }} /></ul></Router>);
  expect(screen.getByRole("img", { name: "err" }).closest("a")).toHaveAttribute("href", `/o/r/commit/${"a".repeat(40)}`);
});
