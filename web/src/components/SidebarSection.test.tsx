import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SidebarSection } from "./SidebarSection";

it("shows the value and opens the picker from the gear", async () => {
  render(<SidebarSection title="Labels" picker={<p>pick one</p>}><span>bug</span></SidebarSection>);
  expect(screen.getByText("bug")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Edit labels" }));
  expect(screen.getByText("pick one")).toBeInTheDocument();
});

it("has no gear without a picker", () => {
  render(<SidebarSection title="Milestone"><span>none</span></SidebarSection>);
  expect(screen.queryByRole("button")).toBeNull();
});
