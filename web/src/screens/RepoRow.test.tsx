import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { RepoRow } from "./RepoRow";

const repo = { id: "1", owner: "bob", name: "atlas-api", description: "The API", visibility: "private" as const, default_branch: "main", is_archived: false, empty: true, size_bytes: 0, pushed_at: null, created_at: "" };

it("links to the Repository and shows visibility, description and emptiness", () => {
  render(<Router><RepoRow repo={repo} /></Router>);
  expect(screen.getByRole("link")).toHaveAttribute("href", "/bob/atlas-api");
  expect(screen.getByText("private")).toBeInTheDocument();
  expect(screen.getByText("The API")).toBeInTheDocument();
  expect(screen.getByText("empty")).toBeInTheDocument();
});
