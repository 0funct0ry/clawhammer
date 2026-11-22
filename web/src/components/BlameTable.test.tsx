import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { BlameTable } from "./BlameTable";

it("shows the commit once per group and numbers every line", () => {
  const groups = [
    { sha: "a".repeat(40), subject: "first", author: "Ann", when: "2026-01-01T00:00:00Z", start: 1, lines: ["one", "two"] },
    { sha: "b".repeat(40), subject: "second", author: "Bob", when: "2026-02-01T00:00:00Z", start: 3, lines: ["three"] },
  ];
  const { container } = render(<Router><BlameTable groups={groups} base="/o/r" /></Router>);
  expect(container.querySelectorAll("tr")).toHaveLength(3);
  expect(screen.getAllByRole("link")).toHaveLength(2);
  expect(screen.getByRole("link", { name: "aaaaaaa" })).toHaveAttribute("href", `/o/r/commit/${"a".repeat(40)}`);
  expect(container.querySelector("#L3")).toBeTruthy();
});
