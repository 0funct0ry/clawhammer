import { render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { NewRelease } from "./NewRelease";

vi.mock("../parts/RepoHead", () => ({ RepoHead: ({ tab }: { tab: string }) => <nav aria-label="Repository">{tab}</nav> }));

it("shows the repository header over an empty state", () => {
  render(<NewRelease owner="bob" repo="atlas-api" />);
  expect(screen.getByLabelText("Repository")).toBeInTheDocument();
  expect(screen.getByText("Releases are not available yet")).toBeInTheDocument();
});
