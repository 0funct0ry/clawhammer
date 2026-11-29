import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { repoBody } from "../../screens/browseScreens.fixtures";
import { PipelineSidebar } from "./PipelineSidebar";

const p = (stem: string, valid: boolean, format = "yaml") => ({ stem, name: stem === "pipeline" ? "ci" : stem, path: `.clawhammer/${stem}.${format}`, format, sha: "a", triggers: [], job_count: 1, valid, last_error: valid ? "" : "boom", errors: [], warnings: [] });

it("lists Pipelines with format badges and a red dot for invalid ones", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/pipelines": { body: { pipelines: [p("pipeline", true), p("release", false, "toml")] } },
  });
  render(<Router><PipelineSidebar owner="bob" repo="atlas-api" active="release" /></Router>);
  expect(await screen.findByRole("link", { name: /ci/ })).toHaveAttribute("href", "/bob/atlas-api/runs/pipelines/pipeline");
  const rel = screen.getByRole("link", { name: /release/ });
  expect(rel).toHaveAttribute("aria-current", "page");
  expect(rel).toHaveTextContent("toml");
  expect(screen.getAllByRole("img", { name: "invalid" })).toHaveLength(1);
  expect(screen.getByRole("link", { name: "All Runs" })).toHaveAttribute("href", "/bob/atlas-api/runs");
  expect(screen.getByRole("link", { name: "Edit Pipeline" })).toHaveAttribute("href", expect.stringContaining("/edit/"));
  expect(screen.getByRole("link", { name: "Secrets" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Runners" })).toBeInTheDocument();
});

it("shows only the fixed links when nothing is defined yet", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/pipelines": { body: { pipelines: [] } } });
  render(<Router><PipelineSidebar owner="bob" repo="atlas-api" active="all" /></Router>);
  expect(await screen.findByText("None yet")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Edit Pipeline" })).toHaveAttribute("href", expect.stringContaining("/new/"));
});
