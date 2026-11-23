import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { BulkActionBar } from "./BulkActionBar";
import { bug } from "../screens/issues.fixtures";

const base = { count: 2, labels: [bug], milestones: [], people: [{ id: "U1", slug: "bob", kind: "user" }], onClear: () => {} };

it("reports the chosen change", async () => {
  const onApply = vi.fn();
  render(<BulkActionBar {...base} onApply={onApply} />);
  expect(screen.getByRole("status")).toHaveTextContent("2 selected");
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(onApply).toHaveBeenLastCalledWith({ state: "closed" });
  await userEvent.click(screen.getByRole("button", { name: "Assign selected" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Me" }));
  expect(onApply).toHaveBeenLastCalledWith({ assignees: ["@me"] });
  await userEvent.click(screen.getByRole("button", { name: "Set milestone on selected" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "No milestone" }));
  expect(onApply).toHaveBeenLastCalledWith({ milestone: "" });
});

it("hides Assign for Pull Requests", () => {
  render(<BulkActionBar {...base} canAssign={false} onApply={() => {}} />);
  expect(screen.queryByRole("button", { name: "Assign selected" })).toBeNull();
});
