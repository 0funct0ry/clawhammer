import { render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { EditFile } from "./EditFile";

vi.mock("../parts/RepoHead", () => ({ RepoHead: () => <nav aria-label="Repository" /> }));

it("names the file being edited", () => {
  render(<EditFile owner="bob" repo="atlas-api" mode="edit" rest="main/README.md" />);
  expect(screen.getByText("Editing main/README.md is not available yet")).toBeInTheDocument();
});

it("offers the new-file empty state", () => {
  render(<EditFile owner="bob" repo="atlas-api" mode="new" rest="main" />);
  expect(screen.getByText("New file is not available yet")).toBeInTheDocument();
});
