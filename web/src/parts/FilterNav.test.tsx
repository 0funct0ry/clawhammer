import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { FilterNav } from "./FilterNav";

it("marks the active filter and toggles a repo filter", async () => {
  const onChange = vi.fn(); const onRepo = vi.fn();
  render(<FilterNav items={[{ id: "a", label: "Assigned to you", token: "assignee:@me" }, { id: "c", label: "Created by you", token: "author:@me" }]} value="a" onChange={onChange} repos={["acme/demo"]} repo="" onRepo={onRepo} />);
  expect(screen.getByRole("button", { name: "Assigned to you" })).toHaveAttribute("aria-current", "true");
  await userEvent.click(screen.getByRole("button", { name: "Created by you" }));
  expect(onChange).toHaveBeenCalledWith("c");
  await userEvent.click(screen.getByRole("button", { name: "acme/demo" }));
  expect(onRepo).toHaveBeenCalledWith("acme/demo");
});
