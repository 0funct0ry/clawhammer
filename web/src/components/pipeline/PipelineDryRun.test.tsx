import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { PipelineDryRun } from "./PipelineDryRun";
import { mockFetch } from "../../test-utils/mockFetch";

it("plans a push to the edited branch and shows the Job tree in a dialog", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/pipelines/ci/plan": { body: { pipeline: "ci", stem: "ci", event: "push", matched: true, jobs: [{ id: "a", key: "a", name: "a", check: "c", image: "i", state: "queued", timeout: "1h", steps: 1 }] } } });
  render(<PipelineDryRun owner="o" repo="r" path=".clawhammer/pipelines/ci.yaml" branch="feat" />);
  await userEvent.click(screen.getByRole("button", { name: "Dry run" }));
  expect(await screen.findByRole("dialog", { name: "Dry run: push" })).toBeInTheDocument();
  expect(await screen.findByLabelText("Planned Jobs")).toBeInTheDocument();
  expect(JSON.parse(String(calls[0].init?.body)).ref).toBe("feat");
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("explains failures", async () => {
  mockFetch({ "POST /api/v1/repos/o/r/pipelines/ci/plan": { status: 422, body: { rule: "pipeline.invalid", detail: "the Pipeline has validation errors; fix them first" } } });
  render(<PipelineDryRun owner="o" repo="r" path=".clawhammer/pipelines/ci.yaml" branch="main" />);
  await userEvent.click(screen.getByRole("button", { name: "Dry run" }));
  expect(await screen.findByText(/validation errors/)).toBeInTheDocument();
});
