import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { issue } from "../screens/issues.fixtures";
import { IssueRow } from "./IssueRow";

it("links to the Issue and shows labels, author and comment count", () => {
  render(<Router><IssueRow issue={issue(7, { title: "Retry is flaky" })} showRepo /></Router>);
  const a = screen.getByRole("link");
  expect(a).toHaveAttribute("href", "/bob/atlas-api/issues/7");
  expect(a).toHaveAttribute("data-row");
  expect(screen.getByText("bug")).toBeInTheDocument();
  expect(a.textContent).toContain("bob/atlas-api #7 opened");
  expect(a.textContent).toContain("💬 2");
});

it("selects through its checkbox without navigating", async () => {
  const onSelect = vi.fn();
  render(<Router><IssueRow issue={issue(7, { milestone: { id: "M", title: "v1", description: "", due_on: null, state: "open", open_issues: 1, closed_issues: 0 } })} selected={false} onSelect={onSelect} /></Router>);
  await userEvent.click(screen.getByRole("checkbox", { name: "Select #7" }));
  expect(onSelect).toHaveBeenCalledWith(true);
  expect(screen.getByRole("link").textContent).toContain("◎ v1");
});

it("shows the rolled-up check state of a Pull Request", () => {
  const pr = issue(8, { kind: "pr", pull: { check_state: "failure" } as never });
  render(<Router><IssueRow issue={pr} /></Router>);
  expect(screen.getByTitle("Checks: failure")).toBeInTheDocument();
});
