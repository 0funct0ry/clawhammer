import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { EventSimulator } from "./EventSimulator";
import { mockFetch } from "../../test-utils/mockFetch";

const plan = { pipeline: "ci", stem: "pipeline", event: "push", matched: true, jobs: [{ id: "lint", key: "lint", name: "lint", check: "ci / lint", image: "x", state: "queued", timeout: "1h", steps: 1 }] };

it("posts the simulated event and shows the planned Jobs", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/pipelines/pipeline/plan": { body: plan } });
  const got = vi.fn();
  render(<EventSimulator owner="o" repo="r" stem="pipeline" defaultRef="main" onPlan={got} />);
  await userEvent.type(screen.getByLabelText("Manual inputs"), "race=true");
  await userEvent.type(screen.getByLabelText("Changed paths"), "docs/a.md");
  await userEvent.click(screen.getByRole("button", { name: "Simulate" }));
  expect(await screen.findByLabelText("Planned Jobs")).toBeInTheDocument();
  const body = JSON.parse(String(calls[0].init?.body));
  expect(body).toEqual({ event: "push", ref: "main", inputs: { race: "true" }, changed_paths: ["docs/a.md"] });
  expect(got).toHaveBeenCalledWith(plan);
});

it("shows a server error", async () => {
  mockFetch({ "POST /api/v1/repos/o/r/pipelines/pipeline/plan": { status: 422, body: { rule: "input.unknown", detail: 'Unknown input "x".' } } });
  render(<EventSimulator owner="o" repo="r" stem="pipeline" defaultRef="main" />);
  await userEvent.click(screen.getByRole("button", { name: "Simulate" }));
  expect(await screen.findByText('Unknown input "x".')).toBeInTheDocument();
});

it("lets you pick another event with the custom select", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/pipelines/pipeline/plan": { body: plan } });
  render(<EventSimulator owner="o" repo="r" stem="pipeline" defaultRef="main" />);
  await userEvent.click(screen.getByRole("combobox", { name: "Event" }));
  await userEvent.click(screen.getByRole("option", { name: "manual" }));
  await userEvent.click(screen.getByRole("button", { name: "Simulate" }));
  await screen.findByLabelText("Planned Jobs");
  expect(JSON.parse(String(calls[0].init?.body)).event).toBe("manual");
});
