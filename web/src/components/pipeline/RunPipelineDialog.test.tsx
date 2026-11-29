import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { RunPipelineDialog } from "./RunPipelineDialog";

const sum = (stem: string, triggers: string[]) => ({ stem, name: stem, path: `.clawhammer/${stem}.yaml`, format: "yaml", sha: "a", triggers, job_count: 1, valid: true, errors: [], warnings: [] });
const base = "GET /api/v1/repos/o/r";
function routes(extra = {}) {
  return mockFetch({
    [`${base}/pipelines`]: { body: { pipelines: [sum("ci", ["push"]), sum("release", ["manual"])] } },
    [`${base}/pipelines/release`]: { body: { ...sum("release", ["manual"]), blob_sha: "", source: "", model: { on: { manual: { inputs: { version: { type: "string", required: true, description: "Release version" }, dry_run: { type: "bool", default: true } } } } } } },
    [`${base}/refs/branches`]: { body: { items: [{ name: "main" }, { name: "dev" }] } },
    [`${base}/refs/tags`]: { body: { items: [{ name: "v1" }] } },
    "POST /api/v1/repos/o/r/pipelines/release/runs": { status: 201, body: { number: 12 } },
    ...extra,
  });
}

it("offers only manual-capable Pipelines and generates their inputs with defaults", async () => {
  routes();
  render(<Router><RunPipelineDialog owner="o" repo="r" open onClose={() => {}} /></Router>);
  expect(await screen.findByLabelText("version *")).toBeInTheDocument();
  expect(screen.getByText("Release version")).toBeInTheDocument();
  expect(screen.getByRole("switch", { name: "dry_run" })).toHaveAttribute("aria-checked", "true");
  await userEvent.click(screen.getByRole("combobox", { name: "Pipeline" }));
  expect(screen.getAllByRole("option").map((o) => o.textContent?.replace("✓", ""))).toEqual(["release"]);
});

it("starts the Run with the chosen ref and inputs and opens it", async () => {
  const calls = routes();
  const closed = vi.fn();
  render(<Router><RunPipelineDialog owner="o" repo="r" open onClose={closed} /></Router>);
  await userEvent.type(await screen.findByLabelText("version *"), "1.2.3");
  await userEvent.click(screen.getByRole("combobox", { name: "Branch or tag" }));
  await userEvent.click(screen.getByRole("option", { name: "tag: v1" }));
  await userEvent.click(screen.getByRole("button", { name: "Run Pipeline" }));
  await waitFor(() => expect(calls.find((c) => c.key.startsWith("POST"))?.init?.body).toBe(JSON.stringify({ ref: "v1", inputs: { version: "1.2.3", dry_run: "true" } })));
  await waitFor(() => expect(window.location.pathname).toBe("/o/r/runs/12"));
  expect(closed).toHaveBeenCalled();
});

it("shows a server input error under its field", async () => {
  routes({ "POST /api/v1/repos/o/r/pipelines/release/runs": { status: 422, body: { rule: "input.required", title: "Invalid input", detail: "input version is required" } } });
  render(<Router><RunPipelineDialog owner="o" repo="r" open onClose={() => {}} /></Router>);
  await screen.findByLabelText("version *");
  await userEvent.click(screen.getByRole("button", { name: "Run Pipeline" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("input version is required");
});

it("explains when no Pipeline can run manually", async () => {
  mockFetch({ [`${base}/pipelines`]: { body: { pipelines: [sum("ci", ["push"])] } }, [`${base}/refs/branches`]: { body: { items: [] } }, [`${base}/refs/tags`]: { body: { items: [] } } });
  render(<Router><RunPipelineDialog owner="o" repo="r" open onClose={() => {}} /></Router>);
  expect(await screen.findByText(/No Pipeline can be started manually/)).toBeInTheDocument();
});
