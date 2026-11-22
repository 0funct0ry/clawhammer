import { fireEvent, render, screen } from "@testing-library/react";
import { RolePicker } from "./RolePicker";

it("marks the current role and reports changes", () => {
  const onChange = vi.fn();
  render(<RolePicker value="read" onChange={onChange} />);
  expect(screen.getByRole("radio", { name: "read" })).toHaveAttribute("aria-checked", "true");
  fireEvent.click(screen.getByRole("radio", { name: "write" }));
  expect(onChange).toHaveBeenCalledWith("write");
});
