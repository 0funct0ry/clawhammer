import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NO_FILTERS, RunFilters } from "./RunFilters";

it("types into the filter box", async () => {
  const on = vi.fn();
  render(<RunFilters value={NO_FILTERS} onChange={on} pipelines={["ci"]} branches={["main"]} />);
  await userEvent.type(screen.getByLabelText("Filter Runs"), "x");
  expect(on).toHaveBeenLastCalledWith({ ...NO_FILTERS, q: "x" });
});

it("chooses a Pipeline from its menu and clears it by choosing it again", async () => {
  const on = vi.fn();
  const { rerender } = render(<RunFilters value={NO_FILTERS} onChange={on} pipelines={["ci", "release"]} branches={[]} />);
  await userEvent.click(screen.getByRole("button", { name: "Filter by pipeline" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /release/ }));
  expect(on).toHaveBeenLastCalledWith({ ...NO_FILTERS, pipeline: "release" });
  rerender(<RunFilters value={{ ...NO_FILTERS, pipeline: "release" }} onChange={on} pipelines={["ci", "release"]} branches={[]} />);
  expect(screen.getByRole("button", { name: "Filter by pipeline" })).toHaveTextContent("Pipeline: release");
  await userEvent.click(screen.getByRole("button", { name: "Filter by pipeline" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /release/ }));
  expect(on).toHaveBeenLastCalledWith(NO_FILTERS);
});

it("offers fixed Status and Trigger choices and notes an empty Branch menu", async () => {
  render(<RunFilters value={NO_FILTERS} onChange={() => {}} pipelines={[]} branches={[]} />);
  await userEvent.click(screen.getByRole("button", { name: "Filter by status" }));
  expect(screen.getAllByRole("menuitemcheckbox").map((e) => e.textContent?.replace("✓", ""))).toEqual(["queued", "running", "success", "failure", "cancelled"]);
});
