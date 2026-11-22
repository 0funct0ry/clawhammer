import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { PathCrumbs } from "./PathCrumbs";

it("links every directory and bolds the last segment", () => {
  render(<Router><PathCrumbs base="/o/r" repo="r" refName="main" path="src/pkg/a.go" /></Router>);
  expect(screen.getByRole("link", { name: "pkg" })).toHaveAttribute("href", "/o/r/tree/main/src/pkg");
  expect(screen.getByText("a.go").tagName).toBe("B");
});
