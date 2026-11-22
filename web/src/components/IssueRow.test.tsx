import { render, screen } from "@testing-library/react";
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
