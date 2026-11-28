import { render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { PipelineEditor } from "./PipelineEditor";

vi.mock("../parts/RepoHead", () => ({ RepoHead: ({ tab }: { tab: string }) => <nav aria-label="Repository">{tab}</nav> }));

it("shows the repository header over an empty state", () => {
  render(<PipelineEditor owner="bob" repo="atlas-api" />);
  expect(screen.getByLabelText("Repository")).toBeInTheDocument();
  expect(screen.getByText("The Pipeline editor is not available yet")).toBeInTheDocument();
});
