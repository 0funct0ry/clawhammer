import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { PolicyTomlEditor } from "./PolicyTomlEditor";

it("edits text and announces a validation error", async () => {
  const onChange = vi.fn();
  const { rerender } = render(<PolicyTomlEditor text='tier = "act"' error="" onChange={onChange} />);
  await userEvent.type(screen.getByLabelText("Policy (TOML)"), "!");
  expect(onChange).toHaveBeenCalledWith('tier = "act"!');
  expect(screen.queryByRole("alert")).toBeNull();
  rerender(<PolicyTomlEditor text="x" error="line 1: expected key = value" onChange={onChange} />);
  expect(screen.getByRole("alert")).toHaveTextContent("line 1");
  expect(screen.getByLabelText("Policy (TOML)")).toBeInvalid();
});
