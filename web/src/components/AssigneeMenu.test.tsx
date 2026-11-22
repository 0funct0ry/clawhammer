import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { AssigneeMenu } from "./AssigneeMenu";

it("lists people and reports the picked slug", async () => {
  const onToggle = vi.fn();
  render(<AssigneeMenu people={[{ id: "1", slug: "ann", kind: "user" }, { id: "2", slug: "scout", kind: "agent" }]} selected={["ann"]} onToggle={onToggle} />);
  await userEvent.click(screen.getByRole("button", { name: "Assignee" }));
  expect(screen.getByRole("menuitem", { name: /ann/ }).textContent).toContain("✓");
  await userEvent.click(screen.getByRole("menuitem", { name: /scout/ }));
  expect(onToggle).toHaveBeenCalledWith("scout");
});
