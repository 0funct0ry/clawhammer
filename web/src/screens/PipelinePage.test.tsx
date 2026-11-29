import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { PipelinePage } from "./PipelinePage";

const list = { pipelines: [{ stem: "pipeline", name: "ci", path: ".clawhammer/pipeline.yaml", format: "yaml", sha: "a", triggers: ["push"], job_count: 4, valid: true, errors: [], warnings: [] }] };
const refs = { "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: { items: [{ name: "main", kind: "branch", sha: "a", ahead: 0, behind: 0 }] } }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } } };
const detail = {
  ...list.pipelines[0], blob_sha: "b", source: "version: 1\nname: ci\n",
  model: { on: { push: { branches: ["main"] } } },
  graph: { nodes: [{ key: "lint", name: "lint", needs: [], matrix_size: 1, steps: 1, depth: 0 }, { key: "test", name: "test", needs: ["lint"], matrix_size: 2, steps: 1, depth: 1 }], edges: [{ from: "lint", to: "test" }] },
};
const base = { "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/pipelines": { body: list }, ...refs };

it("shows the Job graph for a valid Pipeline and the triggers with the simulator", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/pipelines/pipeline": { body: detail } });
  render(<Router><PipelinePage owner="bob" repo="atlas-api" stem="pipeline" /></Router>);
  expect(await screen.findByRole("group", { name: "Job graph" })).toBeInTheDocument();
  expect(screen.getByText("×2")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Triggers" }));
  expect(screen.getByRole("list", { name: "Triggers" })).toBeInTheDocument();
  expect(screen.getByRole("region", { name: "Event simulator" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Source" }));
  expect(screen.getByText("version")).toBeInTheDocument();
});

it("opens an invalid Pipeline on Source with the errors panel, no graph, and jumps to the line", async () => {
  const bad = { ...detail, valid: false, graph: undefined, model: undefined, source: "version: 1\nbogus: 1\n", errors: [{ file: ".clawhammer/pipeline.yaml", severity: "error", code: "parse.unknown_key", pointer: "/bogus", line: 2, col: 1, message: 'Unknown key "bogus".' }] };
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/pipelines/pipeline": { body: bad } });
  const { container } = render(<Router><PipelinePage owner="bob" repo="atlas-api" stem="pipeline" /></Router>);
  expect(await screen.findByText("parse.unknown_key")).toBeInTheDocument();
  expect(container.querySelector("#L2")).toHaveClass("hl");
  expect(screen.queryByRole("group", { name: "Job graph" })).toBeNull();
  await userEvent.click(screen.getByRole("tab", { name: "Graph" }));
  expect(screen.getByText("No graph for an invalid Pipeline")).toBeInTheDocument();
  await userEvent.click(screen.getByText(/2:1/));
  expect(container.querySelector("#L2")).toHaveClass("flash");
});

it("explains a Pipeline that does not exist", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/pipelines/nope": { status: 404, body: { rule: "pipeline.not_found", detail: "pipeline not found" } } });
  render(<Router><PipelinePage owner="bob" repo="atlas-api" stem="nope" /></Router>);
  expect(await screen.findByText("Could not load")).toBeInTheDocument();
});
