import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { TreeTable } from "./TreeTable";

const entries = [
  { name: "src", type: "tree" as const, mode: "40000", sha: "1" },
  { name: "a.go", type: "blob" as const, mode: "100644", sha: "2", commit: { sha: "c", subject: "add a", author: "Ann", when: "2026-01-01T00:00:00Z" } },
];

it("links directories to tree and files to blob with the last commit subject", () => {
  render(<Router><TreeTable entries={entries} base="/o/r" refName="main" dir="" /></Router>);
  expect(screen.getByRole("link", { name: /src/ })).toHaveAttribute("href", "/o/r/tree/main/src");
  expect(screen.getByRole("link", { name: /a\.go/ })).toHaveAttribute("href", "/o/r/blob/main/a.go");
  expect(screen.getByText("add a")).toBeInTheDocument();
});

it("adds a parent row inside a directory", () => {
  render(<Router><TreeTable entries={entries} base="/o/r" refName="main" dir="src/deep" /></Router>);
  expect(screen.getByRole("link", { name: ".." })).toHaveAttribute("href", "/o/r/tree/main/src");
  expect(screen.getByRole("link", { name: /a\.go/ })).toHaveAttribute("href", "/o/r/blob/main/src/deep/a.go");
});
