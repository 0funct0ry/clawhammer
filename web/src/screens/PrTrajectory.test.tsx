import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { PrTrajectory } from "./PrTrajectory";

it("shows the filter, the Expand all toggle and an empty state", async () => {
  render(<PrTrajectory />);
  expect(screen.getByText("No Trajectory")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "tool call" }));
  expect(screen.getByRole("radio", { name: "tool call" })).toBeChecked();
  await userEvent.click(screen.getByRole("button", { name: "Expand all" }));
  expect(screen.getByRole("button", { name: "Collapse all" })).toBeInTheDocument();
});
