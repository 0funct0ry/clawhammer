import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { ChecksJobList } from "./ChecksJobList";

const run = { id: "R", number: 2, pipeline: "ci", pipeline_name: "CI", title: "", trigger: "pr", ref: "", sha: "", status: "running", conclusion: "", approval: "none", created_at: "",
  jobs: [{ id: "J1", key: "a", instance_id: "a", name: "a", check: "", attempt: 1, status: "running", conclusion: "" }] };

it("marks required Jobs, selects on click and links to the Run", async () => {
  const pick = vi.fn();
  render(<Router><ChecksJobList owner="o" repo="r" pipelines={[run]} required={[{ check: "ci/a", state: "pending", text: "" }]} selected="" onSelect={pick} onApprove={() => {}} /></Router>);
  expect(screen.getByText("Required")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: /a/ }));
  expect(pick).toHaveBeenCalledWith("J1");
  expect(screen.getByRole("link", { name: "View Run" })).toHaveAttribute("href", "/o/r/runs/2");
});
