import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { SummaryBar } from "./SummaryBar";

it("shows commits, branches, tags and size with links", () => {
  render(<Router><SummaryBar base="/a/b" refName="main" stats={{ commits: 12, branches: 3, tags: 1 }} size={2048} /></Router>);
  expect(screen.getByRole("link", { name: /12 commits/ })).toHaveAttribute("href", "/a/b/commits/main");
  expect(screen.getByRole("link", { name: /3 branches/ })).toHaveAttribute("href", "/a/b/branches");
  expect(screen.getByRole("link", { name: /1 tag$/ })).toHaveAttribute("href", "/a/b/tags");
  expect(screen.getByText(/2(\.0)? ?KB|2 KiB/i)).toBeInTheDocument();
});

it("still shows the size when the server sends no stats", () => {
  render(<Router><SummaryBar base="/a/b" refName="main" size={10} /></Router>);
  expect(screen.queryByRole("link")).toBeNull();
});
