import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { bug, help } from "../screens/issues.fixtures";
import { LabelMenu } from "./LabelMenu";

it("lists labels, marks selected ones and reports the toggled name", async () => {
  const onToggle = vi.fn();
  render(<LabelMenu labels={[bug, help]} selected={["bug"]} onToggle={onToggle} />);
  await userEvent.click(screen.getByRole("button", { name: "Labels" }));
  expect(screen.getByRole("menuitem", { name: /bug/ }).textContent).toContain("✓");
  await userEvent.click(screen.getByRole("menuitem", { name: /help wanted/ }));
  expect(onToggle).toHaveBeenCalledWith("help wanted");
});

it("says so when a Repository has no labels", async () => {
  render(<LabelMenu labels={[]} selected={[]} onToggle={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Labels" }));
  expect(screen.getByText("No labels yet")).toBeInTheDocument();
});
